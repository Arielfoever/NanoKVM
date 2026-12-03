package vm

import (
	"os"
	"os/exec"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"

	"NanoKVM-Server/proto"
	"NanoKVM-Server/service/hid"
	"NanoKVM-Server/service/storage"
	"NanoKVM-Server/service/storage/diskfs"
)

// Boot-partition overrides read by /etc/init.d/S03usbdev when the USB
// gadget (configfs) is (re)armed. Removing a file restores that field's
// factory default. See kvmapp/system/init.d/S03usbdev.
const (
	usbVendorFile       = "/boot/usb.vid"
	usbProductIDFile    = "/boot/usb.pid"
	usbManufacturerFile = "/boot/usb.manufacturer"
	usbProductFile      = "/boot/usb.product"
	usbSerialFile       = "/boot/usb.serial"

	defaultUsbVendorID     = "0x3346"
	defaultUsbProductID    = "0x1009"
	defaultUsbManufacturer = "sipeed"
	defaultUsbProduct      = "NanoKVM"
	defaultUsbSerial       = "0123456789ABCDEF"
)

var (
	// idVendor / idProduct as accepted by configfs: "0x" + 4 hex digits.
	usbIDPattern = regexp.MustCompile(`^0x[0-9a-fA-F]{4}$`)

	// iManufacturer / iProduct / iSerialNumber USB string descriptors:
	// printable ASCII only, capped well under the descriptor length limit.
	usbStringPattern = regexp.MustCompile(`^[\x20-\x7E]{0,32}$`)

	restartUsbGadgetCommands = []string{
		"/etc/init.d/S03usbdev stop",
		"/etc/init.d/S03usbdev start",
	}
)

type usbIdentityField struct {
	path     string
	value    string
	pattern  *regexp.Regexp
	fallback string
}

func usbIdentityFields(req *proto.SetUsbIdentityReq) []usbIdentityField {
	return []usbIdentityField{
		{usbVendorFile, req.VendorID, usbIDPattern, defaultUsbVendorID},
		{usbProductIDFile, req.ProductID, usbIDPattern, defaultUsbProductID},
		{usbManufacturerFile, req.Manufacturer, usbStringPattern, defaultUsbManufacturer},
		{usbProductFile, req.Product, usbStringPattern, defaultUsbProduct},
		{usbSerialFile, req.Serial, usbStringPattern, defaultUsbSerial},
	}
}

// readChipUID returns the SoC unique id used as the default USB serial.
func readChipUID() string {
	data, err := os.ReadFile("/sys/class/cvi-base/base_uid")
	if err != nil {
		return ""
	}
	value := strings.TrimSpace(string(data))
	value = strings.TrimPrefix(value, "UID:")
	value = strings.NewReplacer(" ", "", "\t", "", "\r", "", "\n", "").Replace(value)
	return value
}

// effectiveFieldFallback is the value S03usbdev/S03usbhid derive when no
// /boot/usb.* override exists. It keeps the UI in sync with what the target
// machine actually sees: the packaged product default, the legacy device
// vendor/serial files, and the chip UID serial.
func effectiveFieldFallback(path string) string {
	switch path {
	case usbManufacturerFile:
		if data, err := os.ReadFile(DeviceVendorFile); err == nil {
			if value := strings.TrimSpace(string(data)); value != "" {
				return value
			}
		}
		return defaultUsbManufacturer
	case usbProductFile:
		if data, err := os.ReadFile(DeviceNameDefaultFile); err == nil {
			if value := strings.TrimSpace(string(data)); value != "" {
				return value
			}
		}
		return defaultUsbProduct
	case usbSerialFile:
		if data, err := os.ReadFile(DeviceSerialFile); err == nil {
			if value := strings.TrimSpace(string(data)); value != "" {
				return value
			}
		}
		if uid := readChipUID(); uid != "" {
			return uid
		}
		return defaultUsbSerial
	}
	return ""
}

func readUsbField(path, fallback string) (value string, isCustom bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return fallback, false
	}

	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" {
		return fallback, false
	}

	return trimmed, true
}

// GetUsbIdentity returns the VID/PID and USB string descriptors the HID
// gadget currently identifies itself with, falling back to the packaged and
// legacy defaults for any field that has no /boot override.
func (s *Service) GetUsbIdentity(c *gin.Context) {
	var rsp proto.Response

	vendorID, vendorCustom := readUsbField(usbVendorFile, defaultUsbVendorID)
	productID, productCustom := readUsbField(usbProductIDFile, defaultUsbProductID)
	manufacturer, manufacturerCustom := readUsbField(usbManufacturerFile, effectiveFieldFallback(usbManufacturerFile))
	product, productNameCustom := readUsbField(usbProductFile, effectiveFieldFallback(usbProductFile))
	serial, serialCustom := readUsbField(usbSerialFile, effectiveFieldFallback(usbSerialFile))

	rsp.OkRspWithData(c, &proto.GetUsbIdentityRsp{
		VendorID:     vendorID,
		ProductID:    productID,
		Manufacturer: manufacturer,
		Product:      product,
		Serial:       serial,
		IsCustom:     vendorCustom || productCustom || manufacturerCustom || productNameCustom || serialCustom,
	})

	log.Debugf("get usb identity success")
}

type usbIdentityChange struct {
	path  string
	value string
	reset bool
}

// planUsbIdentityChanges compares the submitted form with the effective
// values and returns only the files that actually have to change. An empty
// field removes an existing /boot override; an unchanged fallback value is
// not persisted as an override.
func planUsbIdentityChanges(fields []usbIdentityField) []usbIdentityChange {
	var changes []usbIdentityChange
	for _, f := range fields {
		_, err := os.Stat(f.path)
		custom := err == nil
		effective := f.fallback
		if custom {
			if data, err := os.ReadFile(f.path); err == nil {
				effective = strings.TrimSpace(string(data))
			}
		} else {
			effective = effectiveFieldFallback(f.path)
			if effective == "" {
				effective = f.fallback
			}
		}

		if f.value == "" {
			if !custom {
				continue
			}
			changes = append(changes, usbIdentityChange{path: f.path, reset: true})
			continue
		}
		if f.value == effective {
			continue
		}
		changes = append(changes, usbIdentityChange{path: f.path, value: f.value})
	}
	return changes
}

// SetUsbIdentity updates the VID/PID and USB string descriptors the HID
// gadget presents to the host, then re-arms the USB gadget so the change
// takes effect on the next enumeration. An empty field resets that field
// to the NanoKVM default. HID input is paused for the brief re-enumeration
// window, same as toggling a virtual device (see UpdateVirtualDevice).
func (s *Service) SetUsbIdentity(c *gin.Context) {
	var req proto.SetUsbIdentityReq
	var rsp proto.Response

	if err := proto.ParseFormRequest(c, &req); err != nil {
		rsp.ErrRsp(c, -1, "invalid arguments")
		return
	}

	fields := usbIdentityFields(&req)

	for _, f := range fields {
		if f.value == "" {
			continue
		}
		if !f.pattern.MatchString(f.value) {
			rsp.ErrRsp(c, -2, "invalid arguments")
			return
		}
	}

	// The form submits the values it displays. A displayed value that is still
	// the device default must not be persisted as an explicit override: that
	// would, for example, pin the USB serial to 0123456789ABCDEF and override
	// the chip-UID serial that main derives for every device.
	changes := planUsbIdentityChanges(fields)
	if len(changes) == 0 {
		rsp.OkRsp(c)
		log.Debugf("usb identity unchanged; gadget not restarted")
		return
	}

	// Re-arming the gadget drops and re-attaches the emulated USB disk. While
	// the raw data partition is handed to the target machine the host may have
	// it mounted; a re-enumeration at that point can corrupt it. Take the
	// media transition lock first, re-check, and only then write the files:
	// a refused request must not leave a new identity behind that applies on
	// the next boot. The mount flow in UpdateVirtualDevice takes the same
	// lock, so the state cannot change between the check and the restart.
	unlock, err := storage.LockVirtualDiskTransition()
	if err != nil {
		rsp.ErrRsp(c, -6, err.Error())
		return
	}
	defer unlock()

	if diskAttached() {
		rsp.ErrRsp(c, -6, "detach the virtual disk before changing the USB identity")
		return
	}

	for _, change := range changes {
		if change.reset {
			if err := os.Remove(change.path); err != nil && !os.IsNotExist(err) {
				rsp.ErrRsp(c, -3, "reset failed")
				return
			}
			continue
		}
		if err := os.WriteFile(change.path, []byte(change.value), 0o644); err != nil {
			rsp.ErrRsp(c, -4, "write failed")
			return
		}
	}

	// get_boot files live on a FAT partition without a journal; make the new
	// identity survive a power cut immediately after the request.
	if err := diskfs.SyncDir(bootMountPoint); err != nil {
		log.Warnf("sync %s after USB identity change: %s", bootMountPoint, err)
	}

	h := hid.GetHid()
	h.Lock()
	h.CloseNoLock()

	var cmdErr error
	for _, command := range restartUsbGadgetCommands {
		if err := exec.Command("sh", "-c", command).Run(); err != nil {
			cmdErr = err
			break
		}
	}

	h.OpenNoLock()
	h.Unlock()

	if cmdErr != nil {
		rsp.ErrRsp(c, -5, "apply failed")
		return
	}

	rsp.OkRsp(c)
	log.Debugf("set usb identity: vid=%s pid=%s manufacturer=%q product=%q",
		req.VendorID, req.ProductID, req.Manufacturer, req.Product)
}
