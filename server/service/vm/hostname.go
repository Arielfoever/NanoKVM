package vm

import (
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"

	"NanoKVM-Server/proto"

	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
)

// A hostname is written to /etc/hostname, /boot/hostname and /etc/kvm/device-name,
// and is substituted into /etc/hosts by the boot script. It is a network name
// only; the USB product string is controlled separately by the USB identity
// settings. Restrict it to the RFC 1123 character set so it can never carry
// sed/awk metacharacters or spaces.
var hostnamePattern = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9-]{0,61}[A-Za-z0-9])?$`)

const (
	BootHostnameFile      = "/boot/hostname"
	EtcHostname           = "/etc/hostname"
	EtcHosts              = "/etc/hosts"
	DeviceNameFile        = "/etc/kvm/device-name"
	DeviceNameDefaultFile = "/kvmapp/system/device-name.default"
)

func (s *Service) SetHostname(c *gin.Context) {
	var req proto.SetHostnameReq
	var rsp proto.Response

	if err := proto.ParseFormRequest(c, &req); err != nil {
		rsp.ErrRsp(c, -1, "invalid arguments")
		return
	}

	if !hostnamePattern.MatchString(req.Hostname) {
		rsp.ErrRsp(c, -1, "invalid hostname")
		return
	}

	dataRead, err := os.ReadFile(EtcHostname)
	if err != nil {
		rsp.ErrRsp(c, -1, "read Hostname failed")
		return
	}

	oldHostname := strings.Replace(string(dataRead), "\n", "", -1)

	if oldHostname != req.Hostname {
		dataRead, err = os.ReadFile(EtcHosts)
		if err != nil {
			rsp.ErrRsp(c, -1, "read Hosts failed")
			return
		}

		data := []byte(strings.Replace(string(dataRead), oldHostname, req.Hostname, -1))

		if err := os.WriteFile(EtcHosts, data, 0o644); err != nil {
			rsp.ErrRsp(c, -2, "failed to write data")
			return
		}
	}

	data := []byte(fmt.Sprintf("%s", req.Hostname))

	if err := os.WriteFile(DeviceNameFile, data, 0o644); err != nil {
		rsp.ErrRsp(c, -2, "failed to write data")
		return
	}

	if err := os.WriteFile(BootHostnameFile, data, 0o644); err != nil {
		rsp.ErrRsp(c, -2, "failed to write data")
		return
	}

	if err := os.WriteFile(EtcHostname, data, 0o644); err != nil {
		rsp.ErrRsp(c, -3, "failed to write data")
		return
	}

	rsp.OkRsp(c)
	log.Debugf("set Hostname: %s", req.Hostname)

	_ = exec.Command("hostname", "-F", EtcHostname).Run()
}

func (s *Service) GetHostname(c *gin.Context) {
	var rsp proto.Response

	// /etc/kvm/device-name is the single source of truth for the hostname;
	// fall back to /etc/hostname. It is not a USB product source.
	data, err := os.ReadFile(DeviceNameFile)
	if err != nil {
		data, err = os.ReadFile(EtcHostname)
		if err != nil {
			rsp.ErrRsp(c, -1, "read Hostname failed")
			return
		}
	}

	rsp.OkRspWithData(c, &proto.GetHostnameRsp{
		Hostname: strings.Replace(string(data), "\n", "", -1),
	})
	log.Debugf("get Hostname successful")
}
