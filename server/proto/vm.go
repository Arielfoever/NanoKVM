package proto

import "NanoKVM-Server/hardware/lontium"

type IP struct {
	Name    string `json:"name"`
	Addr    string `json:"addr"`
	Version string `json:"version"`
	Type    string `json:"type"`
}

type GetInfoRsp struct {
	IPs         []IP   `json:"ips"`
	Mdns        string `json:"mdns"`
	Image       string `json:"image"`
	Application string `json:"application"`
	DeviceKey   string `json:"deviceKey"`
}

type GetHardwareRsp struct {
	Version string `json:"version"`
}

type SetGpioReq struct {
	Type     string `validate:"required"`  // reset / power
	Duration uint   `validate:"omitempty"` // press time (unit: milliseconds)
}

type GetGpioRsp struct {
	PWR bool `json:"pwr"` // power led
	HDD bool `json:"hdd"` // hdd led
}

type SetScreenReq struct {
	Type  string `validate:"required,oneof=type fps quality gop"`
	Value int    `validate:"number"` // value
}

type GetScriptsRsp struct {
	Files []string `json:"files"`
}

type UploadScriptRsp struct {
	File string `json:"file"`
}

type RunScriptReq struct {
	Name string `validate:"required"`
	Type string `validate:"required"` // foreground | background
}

type RunScriptRsp struct {
	Log string `json:"log"`
}

type DeleteScriptReq struct {
	Name string `validate:"required"`
}

// autostart
type GetAutostartRsp struct {
	Files []string `json:"files"`
}

type UploadAutostartReq struct {
	Content string `json:"content"`
}

type GetVirtualDeviceRsp struct {
	Network bool `json:"network"`
	Media   bool `json:"media"`
	Disk    bool `json:"disk"`
}

type UpdateVirtualDeviceReq struct {
	Device string `validate:"required"`
	// Enable turns the device on or off instead of toggling it. A caller that
	// says "enable" must not switch a running device off because it happened to
	// be already on.
	Enable *bool `json:"enable"`
}

type UpdateVirtualDeviceRsp struct {
	On bool `json:"on"`
}

type GetUsbIdentityRsp struct {
	VendorID     string `json:"vendorId"`     // idVendor, e.g. "0x3346"
	ProductID    string `json:"productId"`    // idProduct, e.g. "0x1009"
	Manufacturer string `json:"manufacturer"` // iManufacturer string descriptor
	Product      string `json:"product"`      // iProduct string descriptor
	Serial       string `json:"serial"`       // iSerialNumber string descriptor
	IsCustom     bool   `json:"isCustom"`     // true if any field overrides the default
}

type SetUsbIdentityReq struct {
	VendorID     string `validate:"omitempty"`
	ProductID    string `validate:"omitempty"`
	Manufacturer string `validate:"omitempty"`
	Product      string `validate:"omitempty"`
	Serial       string `validate:"omitempty"`
}

type SetMemoryLimitReq struct {
	Enabled bool  `validate:"omitempty"`
	Limit   int64 `validate:"omitempty"`
}

type GetMemoryLimitRsp struct {
	Enabled bool  `json:"enabled"`
	Limit   int64 `json:"limit"`
}

type SetOledReq struct {
	Sleep int `validate:"omitempty"`
}

type GetOLEDRsp struct {
	Exist bool `json:"exist"`
	Sleep int  `json:"sleep"`
}

type GetGetHdmiStateRsp struct {
	Enabled     bool              `json:"enabled"` // Saved user preference, independent of idle power-off.
	Signal      bool              `json:"signal"`  // Physical receiver timing, not SDK capture health.
	IdleTimeout int               `json:"idleTimeout"`
	Receiver    *lontium.Status   `json:"receiver,omitempty"`
	Capture     *HDMICaptureState `json:"capture,omitempty"`
	ReadError   string            `json:"readError,omitempty"`
}

type HDMICaptureState struct {
	State            string `json:"state"`
	Result           int    `json:"result"`
	ReceiverSequence uint64 `json:"receiverSequence"`
}

type SetHdmiIdleTimeoutReq struct {
	Minutes int `validate:"gte=0,lte=10080"`
}

type GetSSHStateRsp struct {
	Enabled bool `json:"enabled"`
}

type GetSwapRsp struct {
	Size int64 `json:"size"` // unit: MB
}

type SetSwapReq struct {
	Size int64 `validate:"omitempty"` // unit: MB
}

type GetMouseJigglerRsp struct {
	Enabled bool   `json:"enabled"`
	Mode    string `json:"mode"`
}

type SetMouseJigglerReq struct {
	Enabled bool   `validate:"omitempty"`
	Mode    string `validate:"omitempty"`
}

type GetMdnsStateRsp struct {
	Enabled bool `json:"enabled"`
}

type ServiceState struct {
	Enabled bool `json:"enabled"`
}

type GetServicesRsp struct {
	Services map[string]ServiceState `json:"services"`
}

type SetServiceReq struct {
	Service string `validate:"required"`
}

type SetHostnameReq struct {
	Hostname string `validate:"required"`
}

type GetHostnameRsp struct {
	Hostname string `json:"hostname"`
}

type SetDeviceVendorReq struct {
	Vendor string `validate:"omitempty"`
}

type GetDeviceVendorRsp struct {
	Vendor string `json:"vendor"`
}

type SetDeviceSerialReq struct {
	Serial string `validate:"omitempty"`
}

type GetDeviceSerialRsp struct {
	Serial string `json:"serial"`
}

type DiagnosticsVersion struct {
	App            string `json:"app"`
	Image          string `json:"image"`
	Hw             string `json:"hw"`
	HdmiVersion    string `json:"hdmiVersion"`
	DeviceKey      string `json:"deviceKey"`
	Hostname       string `json:"hostname"`
	PreviewUpdates bool   `json:"previewUpdates"`
}

type DiagnosticsVideo struct {
	NowFps      int    `json:"nowFps"`
	State       int    `json:"state"`
	Type        string `json:"type"`
	Width       int    `json:"width"`
	Height      int    `json:"height"`
	Qlty        int    `json:"qlty"`
	Res         int    `json:"res"`
	HdmiSignal  bool   `json:"hdmiSignal"`
	HdmiEnabled bool   `json:"hdmiEnabled"`
}

type DiagnosticsFirewall struct {
	InputPolicy string `json:"inputPolicy"`
}

type GetDiagnosticsRsp struct {
	Version   DiagnosticsVersion  `json:"version"`
	Video     DiagnosticsVideo    `json:"video"`
	Processes map[string]bool     `json:"processes"`
	Firewall  DiagnosticsFirewall `json:"firewall"`
}

type SetWebTitleReq struct {
	Title string `validate:"omitempty"`
}

type GetWebTitleRsp struct {
	Title string `json:"title"`
}

type SetTlsReq struct {
	Enabled bool `validate:"omitempty"`
}

type InputRegion struct {
	Mode               string               `json:"mode"`
	FrameWidth         int                  `json:"frameWidth"`
	FrameHeight        int                  `json:"frameHeight"`
	Left               int                  `json:"left"`
	Top                int                  `json:"top"`
	Width              int                  `json:"width"`
	Height             int                  `json:"height"`
	Resolutions        []OriginalResolution `json:"resolutions,omitempty"`
	SelectedResolution string               `json:"selectedResolution"`
	Regions            []ManualRegion       `json:"regions,omitempty"`
	SelectedRegion     string               `json:"selectedRegion"`
}

type ManualRegion struct {
	FrameWidth  int `json:"frameWidth"`
	FrameHeight int `json:"frameHeight"`
	Left        int `json:"left"`
	Top         int `json:"top"`
	Width       int `json:"width"`
	Height      int `json:"height"`
}

type OriginalResolution struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

type SetInputRegionReq struct {
	Mode               string                `json:"mode"`
	FrameWidth         *int                  `json:"frameWidth,omitempty"`
	FrameHeight        *int                  `json:"frameHeight,omitempty"`
	Left               *int                  `json:"left,omitempty"`
	Top                *int                  `json:"top,omitempty"`
	Width              *int                  `json:"width,omitempty"`
	Height             *int                  `json:"height,omitempty"`
	Resolutions        *[]OriginalResolution `json:"resolutions,omitempty"`
	SelectedResolution *string               `json:"selectedResolution,omitempty"`
	Regions            *[]ManualRegion       `json:"regions,omitempty"`
	SelectedRegion     *string               `json:"selectedRegion,omitempty"`
}

type GetInputRegionRsp struct {
	InputRegion
}

type GetInputResolutionRsp struct {
	Width     uint32          `json:"width"` // Confirmed CSI output, used by capture.
	Height    uint32          `json:"height"`
	Valid     bool            `json:"valid"`
	Receiver  *lontium.Status `json:"receiver,omitempty"`
	ReadError string          `json:"readError,omitempty"`
}

type TerminalSessionInfo struct {
	ID        string `json:"id"`
	Kind      string `json:"kind"` // shell | serial
	Username  string `json:"username,omitempty"`
	Name      string `json:"name,omitempty"`
	Port      string `json:"port,omitempty"`
	Baud      string `json:"baud,omitempty"`
	ClientIP  string `json:"clientIp"`
	UserAgent string `json:"userAgent"`
	CreatedAt int64  `json:"createdAt"` // unix milliseconds
	Attached  bool   `json:"attached"`
}

type GetTerminalSessionsRsp struct {
	Sessions []TerminalSessionInfo `json:"sessions"`
}

type RenameTerminalSessionReq struct {
	Name string `json:"name"`
}
