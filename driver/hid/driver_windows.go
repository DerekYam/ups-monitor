//go:build windows

package hid

import (
	"encoding/binary"
	"log"
	"math"
	"strings"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"

	"ups-monitor/protocol"

	"golang.org/x/sys/windows"
)

// ---- Windows types ----

type GUID struct {
	Data1 uint32
	Data2 uint16
	Data3 uint16
	Data4 [8]byte
}

type SP_DEVICE_INTERFACE_DATA struct {
	cbSize             uint32
	InterfaceClassGUID GUID
	Flags              uint32
	reserved           uintptr
}

type SP_DEVICE_INTERFACE_DETAIL_DATA struct {
	cbSize     uint32
	DevicePath [1]uint16
}

type HIDD_ATTRIBUTES struct {
	Size      uint32
	VendorID  uint16
	ProductID uint16
	Version   uint16
}

type HIDP_CAPS struct {
	Usage                     uint16
	UsagePage                 uint16
	InputReportByteLength     uint16
	OutputReportByteLength    uint16
	FeatureReportByteLength   uint16
	Reserved                  [17]uint16
	NumberLinkCollectionNodes uint16
	NumberInputButtonCaps     uint16
	NumberInputValueCaps      uint16
	NumberInputDataIndices    uint16
	NumberOutputButtonCaps    uint16
	NumberOutputValueCaps     uint16
	NumberOutputDataIndices   uint16
	NumberFeatureButtonCaps   uint16
	NumberFeatureValueCaps    uint16
	NumberFeatureDataIndices  uint16
}

// ---- DLL loading ----

var (
	modSetupAPI = windows.NewLazySystemDLL("setupapi.dll")
	modHID      = windows.NewLazySystemDLL("hid.dll")
	modKernel32 = windows.NewLazySystemDLL("kernel32.dll")

	procSetupDiGetClassDevsW             = modSetupAPI.NewProc("SetupDiGetClassDevsW")
	procSetupDiEnumDeviceInterfaces      = modSetupAPI.NewProc("SetupDiEnumDeviceInterfaces")
	procSetupDiGetDeviceInterfaceDetailW = modSetupAPI.NewProc("SetupDiGetDeviceInterfaceDetailW")
	procSetupDiDestroyDeviceInfoList     = modSetupAPI.NewProc("SetupDiDestroyDeviceInfoList")

	procHidD_GetHidGuid        = modHID.NewProc("HidD_GetHidGuid")
	procHidD_GetAttributes     = modHID.NewProc("HidD_GetAttributes")
	procHidD_GetPreparsedData  = modHID.NewProc("HidD_GetPreparsedData")
	procHidD_FreePreparsedData = modHID.NewProc("HidD_FreePreparsedData")
	procHidD_GetFeature          = modHID.NewProc("HidD_GetFeature")
	procHidD_GetInputReport      = modHID.NewProc("HidD_GetInputReport")
	procHidD_GetIndexedString    = modHID.NewProc("HidD_GetIndexedString")
	procHidD_GetManufacturerString = modHID.NewProc("HidD_GetManufacturerString")
	procHidD_GetProductString      = modHID.NewProc("HidD_GetProductString")
	procHidD_GetSerialNumberString = modHID.NewProc("HidD_GetSerialNumberString")
	procHidP_GetCaps             = modHID.NewProc("HidP_GetCaps")
	procHidP_GetUsageValue     = modHID.NewProc("HidP_GetUsageValue")

	procCreateFileW         = modKernel32.NewProc("CreateFileW")
	procReadFile            = modKernel32.NewProc("ReadFile")
	procCloseHandle         = modKernel32.NewProc("CloseHandle")
	procCreateEventW        = modKernel32.NewProc("CreateEventW")
	procResetEvent          = modKernel32.NewProc("ResetEvent")
	procWaitForSingleObject = modKernel32.NewProc("WaitForSingleObject")
	procCancelIoEx          = modKernel32.NewProc("CancelIoEx")
	procGetOverlappedResult = modKernel32.NewProc("GetOverlappedResult")
)

// ---- constants ----

type OVERLAPPED struct {
	Internal     uintptr
	InternalHigh uintptr
	Offset       uint32
	OffsetHigh   uint32
	HEvent       uintptr
}

const (
	DIGCF_PRESENT         = 0x00000002
	DIGCF_DEVICEINTERFACE = 0x00000010
	DIGCF_ALLCLASSES      = 0x00000004

	INVALID_HANDLE_VALUE = ^uintptr(0)

	GENERIC_READ         = 0x80000000
	GENERIC_WRITE        = 0x40000000
	FILE_SHARE_READ      = 0x00000001
	FILE_SHARE_WRITE     = 0x00000002
	OPEN_EXISTING        = 3
	FILE_FLAG_OVERLAPPED = 0x40000000

	HidP_Input   = 0
	HidP_Output  = 1
	HidP_Feature = 2

	// HID usage pages
	UsagePage_PowerDevice     = 0x0084
	UsagePage_BatterySystem   = 0x0085
	UsagePage_Uninterruptible = 0x0086

	// Power Device usage IDs (page 0x84)
	Usage_Voltage           = 0x0030
	Usage_Current           = 0x0031
	Usage_Frequency         = 0x0032
	Usage_Temperature       = 0x0033
	Usage_Capacity          = 0x0034
	Usage_Load              = 0x0035
	Usage_ConfigVoltage     = 0x0040
	Usage_ConfigFrequency   = 0x0042
	Usage_ConfigTemperature = 0x0046

	// Battery System usage IDs (page 0x85)
	Usage_RemainingCapacity  = 0x0066
	Usage_FullChargeCapacity = 0x0067

	// Battery status / flags
	Usage_BatteryStatus = 0x0065

	// Generic Desktop usages
	UsagePage_GenericDesktop = 0x0001

	// MEC0003 / Mega(USB) descriptor query buffer size.
	// NUT captures show a wLength of 0x66 (102) bytes; use a bit more headroom.
	megaDescriptorBufLen = 128
)

// ---- Windows implementation ----

type windowsDriver struct {
	handle     windows.Handle
	syncHandle windows.Handle // non-overlapped, required by HidD_GetFeature/GetInputReport
	preparsed  windows.Handle // PHIDP_PREPARSED_DATA
	caps       HIDP_CAPS
	reportBuf  []byte
	path       string
	closed     bool

	// Cached VID/PID for identification
	vid, pid uint16

	// Cached device strings (read once at open)
	manufacturer string
	model        string
	version      string

	// Overlapped I/O for timed reads
	readEvent windows.Handle
	readBuf   []byte
}

const readTimeoutMs = 2000 // 2 second timeout for ReadFile

func OpenUPS() (Driver, error) {
	d := &windowsDriver{}
	if err := d.Open(); err != nil {
		return nil, err
	}
	return d, nil
}

func (d *windowsDriver) Open() error {
	hidLog("Starting HID device enumeration")
	// Try multiple enumeration strategies

	// Strategy 1: standard HID class
	err := d.enumerateHID()
	if err == nil {
		return nil
	}
	hidLog("HID class enumeration failed: %v", err)

	// Strategy 2: enumerate ALL device interfaces and find UPS
	err = d.enumerateAll()
	if err == nil {
		return nil
	}
	hidLog("All-classes enumeration failed: %v", err)

	return err
}

func (d *windowsDriver) enumerateHID() error {
	hidGuid, err := getHidGuid()
	if err != nil {
		return err
	}

	devInfoSet, err := setupDiGetClassDevs(hidGuid, DIGCF_PRESENT|DIGCF_DEVICEINTERFACE)
	if err != nil {
		return err
	}
	defer setupDiDestroyDeviceInfoList(devInfoSet)

	return d.enumerateDevInfo(devInfoSet, hidGuid, "HID")
}

func (d *windowsDriver) enumerateAll() error {
	devInfoSet, err := setupDiGetClassDevs(nil, DIGCF_PRESENT|DIGCF_DEVICEINTERFACE|DIGCF_ALLCLASSES)
	if err != nil {
		return err
	}
	defer setupDiDestroyDeviceInfoList(devInfoSet)

	return d.enumerateDevInfo(devInfoSet, nil, "ALL")
}

func (d *windowsDriver) enumerateDevInfo(devInfoSet uintptr, classGUID *GUID, label string) error {
	var index uint32
	for {
		var ifaceData SP_DEVICE_INTERFACE_DATA
		ifaceData.cbSize = uint32(unsafe.Sizeof(ifaceData))

		err := setupDiEnumDeviceInterfaces(devInfoSet, nil, classGUID, index, &ifaceData)
		if err != nil {
			break
		}
		index++

		path, err := setupDiGetDeviceInterfaceDetail(devInfoSet, &ifaceData)
		if err != nil {
			continue
		}

		if d.tryDevice(path, label) {
			return nil
		}
	}

	hidLog("[%s] No UPS found among %d devices", label, index)
	return syscall.ERROR_FILE_NOT_FOUND
}

func (d *windowsDriver) tryDevice(path string, label string) bool {
	handle, err := openDevice(path)
	if err != nil {
		return false
	}
	defer func() {
		if d.handle != handle {
			windows.CloseHandle(handle)
		}
	}()

	// Get VID/PID (works even without preparsed data)
	attrs := getHidAttributes(handle)

	// Get preparsed data for usage page detection
	preparsed, err := hidDGetPreparsedData(handle)
	if err != nil {
		return false
	}
	defer func() {
		if d.preparsed != preparsed {
			hidDFreePreparsedData(preparsed)
		}
	}()

	caps, err := hidPGetCaps(preparsed)
	if err != nil {
		return false
	}

	hidLog("[%s] device[%s]: VID=%04x PID=%04x UsagePage=%04x Usage=%04x ReportLen=%d",
		label, path, attrs.VendorID, attrs.ProductID, caps.UsagePage, caps.Usage, caps.InputReportByteLength)

	// Check if this is a UPS/Power device
	if isUPSDevice(attrs.VendorID, attrs.ProductID, caps.UsagePage) {
		// Allocate buffers exactly the size the HID driver expects
		inputLen := int(caps.InputReportByteLength)
		if inputLen == 0 {
			inputLen = 64
		}
		d.readBuf = make([]byte, inputLen)
		d.reportBuf = make([]byte, inputLen)

		// Create manual-reset event for overlapped I/O
		evt, _, _ := procCreateEventW.Call(0, 1, 0, 0)
		if evt == 0 {
			return false
		}
		d.readEvent = windows.Handle(evt)
		d.handle = handle
		d.preparsed = preparsed
		d.caps = caps
		d.path = path
		d.vid = attrs.VendorID
		d.pid = attrs.ProductID

		// HidD_GetFeature / HidD_GetInputReport require a non-overlapped handle.
		// Open a second synchronous handle on the same device path.
		if syncH, err := openDeviceSync(path); err == nil {
			d.syncHandle = syncH
			// Cache manufacturer/product/serial strings for the UI.
			d.manufacturer = cleanDeviceString(getDeviceString(syncH, procHidD_GetManufacturerString))
			d.model = cleanDeviceString(getDeviceString(syncH, procHidD_GetProductString))
			d.version = cleanDeviceString(getDeviceString(syncH, procHidD_GetSerialNumberString))
			hidLog("HID strings: manufacturer=%q model=%q version=%q", d.manufacturer, d.model, d.version)
		} else {
			hidLog("UPS found but could not open synchronous handle: %v", err)
		}

		// MEC0003 / Mega(USB) devices need a short warm-up before descriptor
		// queries start returning valid status.
		if d.vid == 0x0001 && d.pid == 0x0000 && d.syncHandle != 0 {
			_, _ = getIndexedString(d.syncHandle, 3, megaDescriptorBufLen)
			time.Sleep(500 * time.Millisecond)
		}

		hidLog("HID UPS FOUND: VID=%04x PID=%04x UsagePage=%04x Usage=%04x ReportLen=%d FeatureLen=%d OutputLen=%d NumInputValues=%d Path=%s",
			d.vid, d.pid, caps.UsagePage, caps.Usage, caps.InputReportByteLength, caps.FeatureReportByteLength, caps.OutputReportByteLength, caps.NumberInputValueCaps, path)
		log.Printf("HID UPS found: VID=%04x PID=%04x", d.vid, d.pid)
		return true
	}

	return false
}

func isUPSDevice(vid, pid uint16, usagePage uint16) bool {
	// Known UPS usage pages
	if usagePage == UsagePage_PowerDevice ||
		usagePage == UsagePage_BatterySystem ||
		usagePage == UsagePage_Uninterruptible {
		return true
	}

	// Known UPS VID/PID (MEC embedded controller)
	if vid == 0x0001 && pid == 0x0000 {
		return true
	}

	return false
}

func (d *windowsDriver) Close() {
	if d.closed {
		return
	}
	d.closed = true
	if d.readEvent != 0 {
		windows.CloseHandle(d.readEvent)
		d.readEvent = 0
	}
	if d.syncHandle != 0 {
		windows.CloseHandle(d.syncHandle)
		d.syncHandle = 0
	}
	if d.preparsed != 0 {
		hidDFreePreparsedData(d.preparsed)
		d.preparsed = 0
	}
	if d.handle != 0 {
		windows.CloseHandle(d.handle)
		d.handle = 0
	}
}

func (d *windowsDriver) Name() string {
	return d.path
}

func (d *windowsDriver) Read() (*protocol.UPSStatus, error) {
	if d.closed || d.handle == 0 {
		return nil, syscall.Errno(windows.ERROR_INVALID_HANDLE)
	}

	// MEC0003 / Mega(USB) protocol: reads status from USB string descriptor index 3.
	if d.vid == 0x0001 && d.pid == 0x0000 {
		return d.readMegaUSBStatus()
	}

	var buf []byte
	var readOK bool

	// Strategy 1: HidD_GetFeature (most USB HID UPS expose status this way)
	if d.caps.FeatureReportByteLength > 0 {
		buf, readOK = d.readFeatureReport()
	}

	// Strategy 2: HidD_GetInputReport
	if !readOK && d.caps.InputReportByteLength > 0 {
		buf, readOK = d.readInputReport()
	}

	// Strategy 3: Overlapped ReadFile with timeout (for devices that push Input reports)
	if !readOK && d.caps.InputReportByteLength > 0 {
		buf, readOK = d.readInputReportFile()
	}

	if !readOK {
		hidLog("Read: all strategies failed")
		return nil, nil
	}

	up := d.caps.UsagePage
	hidLog("Read: report (%d bytes, UsagePage=%04x): % X", len(buf), up, buf)
	log.Printf("HID report (%d bytes): % X", len(buf), buf)

	s := &protocol.UPSStatus{
		Timestamp: time.Now(),
	}

	// The device's declared page may be a container; real values often live
	// inside Power Device (0x84) or Battery System (0x85) collections.
	pages := []uint16{up, UsagePage_PowerDevice, UsagePage_BatterySystem, UsagePage_GenericDesktop}

	// Extract values from both Feature and Input report types
	for _, rt := range []uint16{HidP_Feature, HidP_Input} {
		if s.InputVoltage == 0 {
			s.InputVoltage = d.readFirstUsageValue(rt, pages, []uint16{Usage_Voltage, Usage_ConfigVoltage}, buf)
		}
		if s.InputFreq == 0 {
			s.InputFreq = d.readFirstUsageValue(rt, pages, []uint16{Usage_Frequency, Usage_ConfigFrequency}, buf)
		}
		if s.Temperature == 0 {
			s.Temperature = d.readFirstUsageValue(rt, pages, []uint16{Usage_Temperature, Usage_ConfigTemperature}, buf)
		}
		if s.Capacity == 0 {
			s.Capacity = d.readFirstUsageValue(rt, pages, []uint16{Usage_Capacity, Usage_RemainingCapacity}, buf)
		}
		if s.LoadPercent == 0 {
			s.LoadPercent = int(d.readFirstUsageValue(rt, pages, []uint16{Usage_Load}, buf))
		}
		if s.BatteryStatus == 0 {
			if bs, ok := d.readBatteryStatus(rt, pages, buf); ok {
				s.BatteryStatus = bs
				s.IsCharging = bs == 1
			}
		}
	}

	if s.InputVoltage > 0 {
		s.OutputVoltage = s.InputVoltage
	}
	if s.InputVoltage < 50 {
		s.UtilityFail = true
	}
	if s.BatteryStatus == 2 {
		s.UtilityFail = true
	}

	hidLog("Read: parsed InputV=%.1f Freq=%.1f Temp=%.1f Cap=%.1f Load=%d BatStatus=%d",
		s.InputVoltage, s.InputFreq, s.Temperature, s.Capacity, s.LoadPercent, s.BatteryStatus)

	return s, nil
}

// readFeatureReport tries all common report IDs on the synchronous handle.
func (d *windowsDriver) readFeatureReport() ([]byte, bool) {
	h := d.syncHandle
	if h == 0 {
		h = d.handle
	}
	if h == 0 || d.caps.FeatureReportByteLength == 0 {
		return nil, false
	}

	for rid := 0; rid < 32; rid++ {
		fBuf := make([]byte, d.caps.FeatureReportByteLength)
		fBuf[0] = byte(rid)
		ret, _, _ := procHidD_GetFeature.Call(
			uintptr(h),
			uintptr(unsafe.Pointer(&fBuf[0])),
			uintptr(len(fBuf)),
		)
		if ret != 0 {
			hidLog("Read: HidD_GetFeature(rid=%d) ok (%d bytes)", rid, len(fBuf))
			return fBuf, true
		}
	}
	hidLog("Read: HidD_GetFeature failed for all report IDs")
	return nil, false
}

// readInputReport polls an Input report via HidD_GetInputReport.
func (d *windowsDriver) readInputReport() ([]byte, bool) {
	h := d.syncHandle
	if h == 0 {
		h = d.handle
	}
	if h == 0 || d.caps.InputReportByteLength == 0 {
		return nil, false
	}

	for rid := 0; rid < 32; rid++ {
		iBuf := make([]byte, d.caps.InputReportByteLength)
		iBuf[0] = byte(rid)
		ret, _, _ := procHidD_GetInputReport.Call(
			uintptr(h),
			uintptr(unsafe.Pointer(&iBuf[0])),
			uintptr(len(iBuf)),
		)
		if ret != 0 {
			hidLog("Read: HidD_GetInputReport(rid=%d) ok (%d bytes)", rid, len(iBuf))
			return iBuf, true
		}
	}
	hidLog("Read: HidD_GetInputReport failed for all report IDs")
	return nil, false
}

// readInputReportFile reads an Input report through overlapped ReadFile.
func (d *windowsDriver) readInputReportFile() ([]byte, bool) {
	if d.caps.InputReportByteLength == 0 {
		return nil, false
	}

	procResetEvent.Call(uintptr(d.readEvent))

	overlapped := &OVERLAPPED{HEvent: uintptr(d.readEvent)}
	var rn uint32
	ret, _, _ := procReadFile.Call(
		uintptr(d.handle),
		uintptr(unsafe.Pointer(&d.readBuf[0])),
		uintptr(len(d.readBuf)),
		uintptr(unsafe.Pointer(&rn)),
		uintptr(unsafe.Pointer(overlapped)),
	)
	if ret == 0 {
		// ERROR_IO_PENDING is expected for overlapped operations
		waitRet, _, _ := procWaitForSingleObject.Call(
			uintptr(d.readEvent),
			readTimeoutMs,
		)
		if waitRet == 0 { // WAIT_OBJECT_0
			var bytesRead uint32
			ret2, _, _ := procGetOverlappedResult.Call(
				uintptr(d.handle),
				uintptr(unsafe.Pointer(overlapped)),
				uintptr(unsafe.Pointer(&bytesRead)),
				0, // don't wait
			)
			if ret2 != 0 && bytesRead > 0 {
				hidLog("Read: ReadFile(overlapped) ok (%d bytes)", bytesRead)
				return d.readBuf[:bytesRead], true
			}
		} else {
			// Timeout or failure - cancel IO
			procCancelIoEx.Call(uintptr(d.handle), uintptr(unsafe.Pointer(overlapped)))
			hidLog("Read: ReadFile timed out")
		}
	} else if rn > 0 {
		// Completed synchronously
		hidLog("Read: ReadFile(sync) ok (%d bytes)", rn)
		return d.readBuf[:rn], true
	}
	return nil, false
}

// readMegaUSBStatus implements the Mega(USB) descriptor protocol used by
// MEC0003 (VID=0001 PID=0000). Status is returned as a string descriptor at
// index 3; a second query acts as the ACK that yields the real value.
func (d *windowsDriver) readMegaUSBStatus() (*protocol.UPSStatus, error) {
	h := d.syncHandle
	if h == 0 {
		h = d.handle
	}

	const statusIndex = 3
	const maxAttempts = 3

	var resp string
	for attempt := 0; attempt < maxAttempts; attempt++ {
		// First query primes the device (response is discarded/invalid).
		first, err := getIndexedString(h, statusIndex, megaDescriptorBufLen)
		if err != nil {
			hidLog("MegaUSB: attempt %d first query failed: %v", attempt+1, err)
		} else {
			hidLog("MegaUSB: attempt %d first response: %q", attempt+1, first)
		}

		// The protocol needs a short pause between the two GET requests.
		time.Sleep(200 * time.Millisecond)

		// Second query returns the actual status.
		var err2 error
		resp, err2 = getIndexedString(h, statusIndex, megaDescriptorBufLen)
		if err2 != nil {
			hidLog("MegaUSB: attempt %d second query failed: %v", attempt+1, err2)
			time.Sleep(300 * time.Millisecond)
			continue
		}
		break
	}

	if resp == "" {
		hidLog("MegaUSB: failed to read status after %d attempts", maxAttempts)
		return nil, nil
	}

	hidLog("MegaUSB: status string: %q", resp)
	log.Printf("MegaUSB status string: %q", resp)

	s, err := protocol.ParseMegaUSB([]byte(resp))
	if err != nil {
		hidLog("MegaUSB: parse error: %v", err)
		return nil, nil
	}
	s.Timestamp = time.Now()

	// Fill in static device/rated info that the Mega(USB) status string does not provide.
	if s.Manufacturer == "" {
		s.Manufacturer = d.manufacturer
	}
	if s.Model == "" {
		s.Model = d.model
	}
	if s.Version == "" && !looksLikeMegaStatus(d.version) {
		s.Version = d.version
	}
	if s.Manufacturer == "" && d.vid == 0x0001 && d.pid == 0x0000 {
		s.Manufacturer = "MEC"
	}
	if s.Model == "" && d.vid == 0x0001 && d.pid == 0x0000 {
		s.Model = "MEC0003 HID UPS"
	}

	if s.RatedVoltage == 0 && s.OutputVoltage > 100 {
		s.RatedVoltage = math.Round(s.OutputVoltage/10) * 10
	}
	if s.RatedFrequency == 0 && s.InputFreq > 40 {
		s.RatedFrequency = math.Round(s.InputFreq)
	}
	if s.RatedBattVoltage == 0 && s.BatteryVoltage > 0 {
		s.RatedBattVoltage = 12.0
	}

	// Provide a rough capacity estimate for the topology / UI when the protocol
	// does not report one. Treat 12 V lead-acid: 90% -> 0%, 110% -> 100%.
	if s.Capacity == 0 && s.RatedBattVoltage > 0 {
		minV := s.RatedBattVoltage * 0.9
		maxV := s.RatedBattVoltage * 1.1
		switch {
		case s.BatteryVoltage >= maxV:
			s.Capacity = 100
		case s.BatteryVoltage <= minV:
			s.Capacity = 0
		default:
			s.Capacity = ((s.BatteryVoltage - minV) / (maxV - minV)) * 100
		}
	}

	hidLog("MegaUSB: parsed InputV=%.1f OutputV=%.1f Load=%d Freq=%.1f BattV=%.1f Temp=%.1f SBits=%08b",
		s.InputVoltage, s.OutputVoltage, s.LoadPercent, s.InputFreq, s.BatteryVoltage, s.Temperature, parseSBitsByte(s.SBits))
	return s, nil
}

// parseSBitsByte converts SBits back to a byte for logging.
func parseSBitsByte(sb protocol.SBits) byte {
	var b byte
	if sb.UtilityFail {
		b |= 0x01
	}
	if sb.BatteryLow {
		b |= 0x02
	}
	if sb.BypassActive {
		b |= 0x04
	}
	if sb.UPSFailed {
		b |= 0x08
	}
	if sb.UPSType {
		b |= 0x10
	}
	if sb.TestInProgress {
		b |= 0x20
	}
	if sb.ShutdownActive {
		b |= 0x40
	}
	if sb.BeeperOn {
		b |= 0x80
	}
	return b
}

// getIndexedString retrieves a USB string descriptor by index using hid.dll.
func getIndexedString(handle windows.Handle, index, bufLen uint32) (string, error) {
	if handle == 0 {
		return "", syscall.Errno(windows.ERROR_INVALID_HANDLE)
	}
	buf := make([]uint16, bufLen)
	ret, _, err := procHidD_GetIndexedString.Call(
		uintptr(handle),
		uintptr(index),
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(len(buf)*2),
	)
	if ret == 0 {
		return "", err
	}

	// Find null terminator.
	end := len(buf)
	for i, v := range buf {
		if v == 0 {
			end = i
			break
		}
	}
	decoded := utf16.Decode(buf[:end])

	// The device returns ASCII payload; keep only printable characters and
	// drop framing junk like parentheses or quotes.
	var sb strings.Builder
	for _, r := range decoded {
		if r >= 32 && r <= 126 {
			if r != '(' && r != ')' && r != '"' && r != '`' {
				sb.WriteRune(r)
			}
		}
	}
	return sb.String(), nil
}

// getDeviceString reads a fixed USB string descriptor (manufacturer/product/serial).
func getDeviceString(handle windows.Handle, proc *windows.LazyProc) string {
	if handle == 0 {
		return ""
	}
	buf := make([]uint16, megaDescriptorBufLen)
	ret, _, _ := proc.Call(
		uintptr(handle),
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(len(buf)*2),
	)
	if ret == 0 {
		return ""
	}
	end := len(buf)
	for i, v := range buf {
		if v == 0 {
			end = i
			break
		}
	}
	return string(utf16.Decode(buf[:end]))
}

// cleanDeviceString keeps only printable ASCII and trims whitespace from a
// descriptor string.
func cleanDeviceString(s string) string {
	var sb strings.Builder
	for _, r := range s {
		if r >= 32 && r <= 126 {
			sb.WriteRune(r)
		}
	}
	return strings.TrimSpace(sb.String())
}

// looksLikeMegaStatus returns true if a descriptor string is actually the
// Mega(USB) status payload (e.g. the serial-number descriptor on some devices).
func looksLikeMegaStatus(s string) bool {
	return len(s) > 30 || len(strings.Fields(s)) > 3
}

// readFirstUsageValue returns the first non-zero value found across a set of
// usage pages and usage IDs, scaled by 0.1 unless the value is unreasonably large.
func (d *windowsDriver) readFirstUsageValue(reportType uint16, pages, usages []uint16, report []byte) float64 {
	for _, page := range pages {
		for _, usage := range usages {
			if v, ok := d.getUsageValue(reportType, page, usage, report); ok {
				return d.scaleValue(v)
			}
		}
	}
	return 0
}

func (d *windowsDriver) scaleValue(v uint32) float64 {
	// Try as 0.1-scaled value first
	f := float64(v) / 10.0
	// If result is unreasonably large, it might be raw unscaled
	if f > 5000 {
		return float64(v)
	}
	return f
}

// readBatteryStatus searches the candidate pages for a BatteryStatus usage value.
func (d *windowsDriver) readBatteryStatus(reportType uint16, pages []uint16, report []byte) (int, bool) {
	for _, page := range pages {
		if v, ok := d.getUsageValue(reportType, page, Usage_BatteryStatus, report); ok && v > 0 {
			return int(v), true
		}
	}
	return 0, false
}

// getUsageValue extracts a HID usage value from the report.
func (d *windowsDriver) getUsageValue(reportType, usagePage, usage uint16, report []byte) (uint32, bool) {
	var value uint32
	ret, _, _ := procHidP_GetUsageValue.Call(
		uintptr(reportType),
		uintptr(usagePage),
		0,
		uintptr(usage),
		uintptr(unsafe.Pointer(&value)),
		uintptr(d.preparsed),
		uintptr(unsafe.Pointer(&report[0])),
		uintptr(len(report)),
	)
	if ret == 0x00110000 {
		return value, true
	}
	return 0, false
}

// ---- Windows API wrappers ----

func getHidGuid() (*GUID, error) {
	guid := &GUID{}
	ret, _, err := procHidD_GetHidGuid.Call(uintptr(unsafe.Pointer(guid)))
	if ret == 0 {
		return nil, err
	}
	return guid, nil
}

func setupDiGetClassDevs(classGUID *GUID, flags uint32) (uintptr, error) {
	guidPtr := uintptr(0)
	if classGUID != nil {
		guidPtr = uintptr(unsafe.Pointer(classGUID))
	}
	ret, _, err := procSetupDiGetClassDevsW.Call(
		guidPtr,
		0,
		0,
		uintptr(flags),
	)
	if ret == INVALID_HANDLE_VALUE {
		return 0, err
	}
	return ret, nil
}

func setupDiEnumDeviceInterfaces(devInfoSet uintptr, prev *SP_DEVICE_INTERFACE_DATA, classGUID *GUID, index uint32, ifaceData *SP_DEVICE_INTERFACE_DATA) error {
	guidPtr := uintptr(0)
	if classGUID != nil {
		guidPtr = uintptr(unsafe.Pointer(classGUID))
	}
	ret, _, err := procSetupDiEnumDeviceInterfaces.Call(
		devInfoSet,
		0,
		guidPtr,
		uintptr(index),
		uintptr(unsafe.Pointer(ifaceData)),
	)
	if ret == 0 {
		return err
	}
	return nil
}

func setupDiGetDeviceInterfaceDetail(devInfoSet uintptr, ifaceData *SP_DEVICE_INTERFACE_DATA) (string, error) {
	var detailSize uint32
	ret, _, _ := procSetupDiGetDeviceInterfaceDetailW.Call(
		devInfoSet,
		uintptr(unsafe.Pointer(ifaceData)),
		0,
		0,
		uintptr(unsafe.Pointer(&detailSize)),
		0,
	)
	if ret != 0 {
		return "", syscall.Errno(windows.ERROR_INSUFFICIENT_BUFFER)
	}
	if detailSize == 0 {
		return "", syscall.Errno(windows.ERROR_INVALID_DATA)
	}

	buf := make([]byte, detailSize)
	binary.LittleEndian.PutUint32(buf, uint32(unsafe.Sizeof(SP_DEVICE_INTERFACE_DETAIL_DATA{})))

	ret, _, err := procSetupDiGetDeviceInterfaceDetailW.Call(
		devInfoSet,
		uintptr(unsafe.Pointer(ifaceData)),
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(detailSize),
		0,
		0,
	)
	if ret == 0 {
		return "", err
	}

	pathStart := unsafe.Pointer(&buf[4])
	path := windows.UTF16PtrToString((*uint16)(pathStart))
	return path, nil
}

func setupDiDestroyDeviceInfoList(devInfoSet uintptr) {
	procSetupDiDestroyDeviceInfoList.Call(devInfoSet)
}

func openDevice(path string) (windows.Handle, error) {
	return openDeviceWithFlags(path, FILE_FLAG_OVERLAPPED)
}

func openDeviceSync(path string) (windows.Handle, error) {
	return openDeviceWithFlags(path, 0)
}

func openDeviceWithFlags(path string, flags uint32) (windows.Handle, error) {
	pathPtr, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return 0, err
	}

	ret, _, err := procCreateFileW.Call(
		uintptr(unsafe.Pointer(pathPtr)),
		GENERIC_READ|GENERIC_WRITE,
		FILE_SHARE_READ|FILE_SHARE_WRITE,
		0,
		OPEN_EXISTING,
		uintptr(flags),
		0,
	)
	if ret == INVALID_HANDLE_VALUE {
		// Try with read-only
		ret, _, err = procCreateFileW.Call(
			uintptr(unsafe.Pointer(pathPtr)),
			GENERIC_READ,
			FILE_SHARE_READ|FILE_SHARE_WRITE,
			0,
			OPEN_EXISTING,
			uintptr(flags),
			0,
		)
		if ret == INVALID_HANDLE_VALUE {
			return 0, err
		}
	}
	return windows.Handle(ret), nil
}

func readFile(handle windows.Handle, buf []byte) (uint32, error) {
	var n uint32
	ret, _, err := procReadFile.Call(
		uintptr(handle),
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(len(buf)),
		uintptr(unsafe.Pointer(&n)),
		0,
	)
	if ret == 0 {
		return 0, err
	}
	return n, nil
}

func hidDGetPreparsedData(handle windows.Handle) (windows.Handle, error) {
	var preparsed windows.Handle
	ret, _, err := procHidD_GetPreparsedData.Call(
		uintptr(handle),
		uintptr(unsafe.Pointer(&preparsed)),
	)
	if ret == 0 {
		return 0, err
	}
	return preparsed, nil
}

func hidDFreePreparsedData(preparsed windows.Handle) {
	procHidD_FreePreparsedData.Call(uintptr(preparsed))
}

func hidPGetCaps(preparsed windows.Handle) (HIDP_CAPS, error) {
	var caps HIDP_CAPS
	ret, _, err := procHidP_GetCaps.Call(
		uintptr(preparsed),
		uintptr(unsafe.Pointer(&caps)),
	)
	if ret == 0 {
		return caps, err
	}
	return caps, nil
}

func getHidAttributes(handle windows.Handle) HIDD_ATTRIBUTES {
	var attrs HIDD_ATTRIBUTES
	attrs.Size = uint32(unsafe.Sizeof(attrs))
	procHidD_GetAttributes.Call(
		uintptr(handle),
		uintptr(unsafe.Pointer(&attrs)),
	)
	return attrs
}
