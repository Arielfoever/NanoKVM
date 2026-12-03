package network

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"NanoKVM-Server/proto"

	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
)

const (
	ethernetModeDHCP   = "dhcp"
	ethernetModeStatic = "static"

	ethernetInterface  = "eth0"
	ethernetInitScript = "/etc/init.d/S30eth"
)

var ethernetConfigFile = "/boot/eth.nodhcp"

func (s *Service) GetEthernet(c *gin.Context) {
	var rsp proto.Response

	config, err := readEthernetConfig()
	if err != nil {
		log.Errorf("failed to read ethernet config: %s", err)
		rsp.ErrRsp(c, -1, "failed to read ethernet configuration")
		return
	}

	rsp.OkRspWithData(c, config)
}

func (s *Service) SetEthernet(c *gin.Context) {
	var req proto.SetEthernetReq
	var rsp proto.Response

	if err := proto.ParseFormRequest(c, &req); err != nil {
		rsp.ErrRsp(c, -1, "invalid arguments")
		return
	}

	config := proto.EthernetConfig{Mode: req.Mode, Interface: ethernetInterface}
	if req.Mode == ethernetModeStatic {
		address, gateway, err := validateStaticEthernet(req.Address, req.SubnetMask, req.Gateway)
		if err != nil {
			rsp.ErrRsp(c, -1, err.Error())
			return
		}
		config.Address = address.Addr().String()
		config.SubnetMask = prefixToSubnetMask(address.Bits())
		config.Gateway = gateway.String()
	}

	if err := writeEthernetConfig(config); err != nil {
		log.Errorf("failed to write ethernet config: %s", err)
		rsp.ErrRsp(c, -2, err.Error())
		return
	}

	// Delay the restart so the API response is sent before its own network path is replaced.
	go restartEthernetAfterResponse()
	_ = exec.Command("sync").Run()

	rsp.OkRsp(c)
	log.Infof("set ethernet config: mode=%s address=%s gateway=%s", config.Mode, config.Address, config.Gateway)
}

type ethernetCandidate struct {
	prefix  netip.Prefix
	gateway netip.Addr
}

func readEthernetConfig() (proto.EthernetConfig, error) {
	config := proto.EthernetConfig{Mode: ethernetModeDHCP, Interface: ethernetInterface}

	candidates, err := readEthernetCandidates()
	if err != nil {
		return config, err
	}
	if len(candidates) == 0 {
		return config, nil
	}

	candidate := candidates[0]
	config.Mode = ethernetModeStatic
	config.Address = candidate.prefix.Addr().String()
	config.SubnetMask = prefixToSubnetMask(candidate.prefix.Bits())
	config.Gateway = candidate.gateway.String()
	return config, nil
}

// readEthernetCandidates parses the old /boot/eth.nodhcp form. It may contain
// several candidate addresses, one per line, and an address may omit the
// prefix (S30eth then assumes /16). Invalid lines are skipped instead of
// failing the whole configuration, so a stale first candidate does not make
// the settings page unusable.
func readEthernetCandidates() ([]ethernetCandidate, error) {
	file, err := os.Open(ethernetConfigFile)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var candidates []ethernetCandidate
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		if candidate, ok := parseEthernetCandidate(scanner.Text()); ok {
			candidates = append(candidates, candidate)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return candidates, nil
}

func parseEthernetCandidate(line string) (ethernetCandidate, bool) {
	fields := strings.Fields(line)
	if len(fields) == 0 || len(fields) > 2 {
		return ethernetCandidate{}, false
	}

	inet := fields[0]
	if !strings.Contains(inet, "/") {
		inet += "/16"
	} else if _, err := netip.ParsePrefix(inet); err != nil {
		// S30eth replaces an invalid suffix with /16; do the same so the
		// settings page still shows the address the boot script would use.
		address, addressErr := netip.ParseAddr(strings.SplitN(inet, "/", 2)[0])
		if addressErr != nil || !address.Is4() {
			return ethernetCandidate{}, false
		}
		inet = address.String() + "/16"
	}

	prefix, err := netip.ParsePrefix(inet)
	if err != nil || !prefix.Addr().Is4() || prefix.Bits() < 1 || prefix.Bits() > 30 {
		return ethernetCandidate{}, false
	}

	gateway := defaultEthernetGateway(prefix)
	if len(fields) == 2 {
		gw, err := netip.ParseAddr(fields[1])
		if err != nil || !gw.Is4() || gw.IsUnspecified() || gw.IsLoopback() || gw.IsMulticast() {
			return ethernetCandidate{}, false
		}
		gateway = gw
	}

	return ethernetCandidate{prefix: prefix, gateway: gateway}, true
}

// defaultEthernetGateway mirrors calc_gw in S30eth: the first host address of
// the subnet, except when the configured address itself is that host, in which
// case the last usable address is used.
func defaultEthernetGateway(prefix netip.Prefix) netip.Addr {
	gateway := prefix.Masked().Addr().Next()
	if gateway == prefix.Addr() {
		gateway = ipv4Broadcast(prefix).Prev()
	}
	return gateway
}

func writeEthernetConfig(config proto.EthernetConfig) error {
	switch config.Mode {
	case ethernetModeDHCP:
		if err := os.Remove(ethernetConfigFile); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("failed to enable dhcp: %w", err)
		}
		return nil
	case ethernetModeStatic:
		prefix, gateway, err := validateStaticEthernet(config.Address, config.SubnetMask, config.Gateway)
		if err != nil {
			return err
		}

		contents := fmt.Sprintf("%s %s\n", prefix.String(), gateway.String())
		// Keep any additional candidate addresses the boot script still uses
		// as fallbacks; saving one entry from the settings page must not throw
		// them away. The edited entry becomes the first candidate.
		if candidates, err := readEthernetCandidates(); err == nil && len(candidates) > 1 {
			for _, candidate := range candidates[1:] {
				contents += fmt.Sprintf("%s %s\n", candidate.prefix.String(), candidate.gateway.String())
			}
		}
		tmpFile := ethernetConfigFile + ".tmp"
		if err := os.MkdirAll(filepath.Dir(ethernetConfigFile), 0o755); err != nil {
			return fmt.Errorf("failed to create ethernet configuration directory: %w", err)
		}
		if err := os.WriteFile(tmpFile, []byte(contents), 0o600); err != nil {
			return fmt.Errorf("failed to write ethernet configuration: %w", err)
		}
		if err := os.Rename(tmpFile, ethernetConfigFile); err != nil {
			return fmt.Errorf("failed to save ethernet configuration: %w", err)
		}
		return nil
	default:
		return fmt.Errorf("invalid ethernet mode")
	}
}

func validateStaticEthernet(address string, subnetMask string, gateway string) (netip.Prefix, netip.Addr, error) {
	ip, err := netip.ParseAddr(strings.TrimSpace(address))
	if err != nil || !ip.Is4() || !ip.IsValid() || ip.IsUnspecified() || ip.IsLoopback() || ip.IsMulticast() {
		return netip.Prefix{}, netip.Addr{}, fmt.Errorf("invalid static IP address")
	}
	prefixBits, err := subnetMaskToPrefix(subnetMask)
	if err != nil {
		return netip.Prefix{}, netip.Addr{}, err
	}
	prefix := netip.PrefixFrom(ip, prefixBits)
	if ip == prefix.Masked().Addr() || ip == ipv4Broadcast(prefix) {
		return netip.Prefix{}, netip.Addr{}, fmt.Errorf("invalid static IP address")
	}

	gw, err := netip.ParseAddr(strings.TrimSpace(gateway))
	if err != nil || !gw.Is4() || !gw.IsValid() || gw.IsUnspecified() || gw.IsLoopback() || gw.IsMulticast() {
		return netip.Prefix{}, netip.Addr{}, fmt.Errorf("invalid gateway")
	}
	if !prefix.Contains(gw) || gw == ip || gw == prefix.Masked().Addr() {
		return netip.Prefix{}, netip.Addr{}, fmt.Errorf("gateway must be in the same subnet as the static IP")
	}

	return prefix, gw, nil
}

func subnetMaskToPrefix(subnetMask string) (int, error) {
	mask, err := netip.ParseAddr(strings.TrimSpace(subnetMask))
	if err != nil || !mask.Is4() {
		return 0, fmt.Errorf("invalid subnet mask")
	}

	bytes := mask.As4()
	value := binary.BigEndian.Uint32(bytes[:])
	prefix := 0
	seenZero := false
	for bit := 31; bit >= 0; bit-- {
		isOne := value&(uint32(1)<<bit) != 0
		if isOne {
			if seenZero {
				return 0, fmt.Errorf("subnet mask must be contiguous")
			}
			prefix++
		} else {
			seenZero = true
		}
	}
	if prefix < 1 || prefix > 30 {
		return 0, fmt.Errorf("subnet mask must be between 255.0.0.0 and 255.255.255.252")
	}

	return prefix, nil
}

func prefixToSubnetMask(prefix int) string {
	value := ^uint32(0) << (32 - prefix)
	var mask [4]byte
	binary.BigEndian.PutUint32(mask[:], value)
	return netip.AddrFrom4(mask).String()
}

func ipv4Broadcast(prefix netip.Prefix) netip.Addr {
	address := prefix.Masked().Addr().As4()
	value := binary.BigEndian.Uint32(address[:])
	value |= (uint32(1) << (32 - prefix.Bits())) - 1
	var broadcast [4]byte
	binary.BigEndian.PutUint32(broadcast[:], value)
	return netip.AddrFrom4(broadcast)
}

func restartEthernetAfterResponse() {
	time.Sleep(time.Second)
	if err := exec.Command(ethernetInitScript, "restart").Run(); err != nil {
		log.Errorf("failed to restart ethernet: %s", err)
	}
}
