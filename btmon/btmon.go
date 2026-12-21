package btmon

import (
	"strings"

	"github.com/fako1024/gatt"
)

// MonitorFn denotes a generic function to be executed upon device discovery
type MonitorFn func(p gatt.Peripheral, arg2 *gatt.Advertisement, arg3 int) error

// Monitor denotes a bluetooth device monitor
type Monitor struct {
	deviceIDs   []string
	deviceNames []string

	btDevice gatt.Device
	fn       MonitorFn

	logger Logger
}

// WithDevice sets the Bluetooth device
func WithDevice(btDevice gatt.Device) func(*Monitor) {
	return func(f *Monitor) {
		f.btDevice = btDevice
	}
}

// NewMonitor instantiates a new Monitor struct
func NewMonitor(ids, names []string, fn MonitorFn, logger Logger, opts ...func(*Monitor)) (*Monitor, error) {

	// Initialize a new instance of a Felicita scale
	m := &Monitor{
		deviceIDs:   ids,
		deviceNames: names,
		fn:          fn,
		logger:      logger,
	}

	for _, opt := range opts {
		opt(m)
	}

	// Initialize a new GATT device (if not provided as option)
	if m.btDevice == nil {
		btDevice, err := gatt.NewDevice(defaultBTClientOptions...)
		if err != nil {
			return nil, err
		}
		m.btDevice = btDevice
	}

	return m, m.subscribe()
}

// Close terminates the connection to the device
func (m *Monitor) Close() error {
	_ = m.btDevice.StopScanning()
	return m.btDevice.RemoveAllServices()
}

////////////////////////////////////////////////////////////////////////////////

func (m *Monitor) subscribe() error {

	// Register monitoring handler
	m.btDevice.Handle(
		gatt.AddPeripheralDiscovered(m.genOnPeriphDiscovered()),
	)

	// Initialize the device
	return m.btDevice.Init(m.onStateChanged)
}

//////////////////////////////////////////////////////////////////////////////

func (m *Monitor) onStateChanged(d gatt.Device, s gatt.State) {
	switch s {
	case gatt.StatePoweredOn:
		if err := d.Scan([]gatt.UUID{}, false); err != nil {
			m.logger.Warnf("failed to enable initial scanning: %s", err)
		}
		return
	case gatt.StatePoweredOff:
		return
	default:
		if err := d.StopScanning(); err != nil {
			m.logger.Warnf("failed to stop initial scanning: %s", err)
		}
	}
}

func (m *Monitor) genOnPeriphDiscovered() func(p gatt.Peripheral, arg2 *gatt.Advertisement, arg3 int) {
	return func(p gatt.Peripheral, arg2 *gatt.Advertisement, arg3 int) {

		m.logger.Debugf("discovered device `%s/%s`", p.Name(), p.ID())
		if !m.thisDevice(p) {
			return
		}

		m.logger.Infof("discovered matching device `%s/%s`", p.Name(), p.ID())

		if m.fn != nil {
			if err := m.fn(p, arg2, arg3); err != nil {
				m.logger.Errorf("failed executing function for device `%s/%s`: %s", p.Name(), p.ID(), err)
			}
		}

	}
}

func (m *Monitor) thisDevice(p gatt.Peripheral) bool {

	id, name := p.ID(), p.Name()

	// If no matching rules have been specified, match all as long as the device has either
	// ID or name
	if len(m.deviceIDs) == 0 && len(m.deviceNames) == 0 {
		if id == "" && name == "" {
			return false
		}
		return true
	}

	// Check if name and / or device ID have been overridden
	for _, deviceID := range m.deviceIDs {
		if deviceID != "" && strings.EqualFold(p.ID(), deviceID) {
			return true
		}
	}
	for _, deviceName := range m.deviceNames {
		if deviceName != "" && strings.EqualFold(p.Name(), deviceName) {
			return true
		}
	}

	return false
}
