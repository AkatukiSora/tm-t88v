//go:build cgo && libusb

package tmt88v

import (
	"context"

	"github.com/google/gousb"
)

func openUSBContext() (usbContext, error) {
	return &gousbContextAdapter{ctx: gousb.NewContext()}, nil
}

type gousbContextAdapter struct {
	ctx *gousb.Context
}

func (a *gousbContextAdapter) OpenDeviceWithVIDPID(vid, pid uint16) (usbDevice, error) {
	dev, err := a.ctx.OpenDeviceWithVIDPID(gousb.ID(vid), gousb.ID(pid))
	if err != nil {
		return nil, err
	}
	if dev == nil {
		return nil, nil
	}
	return &gousbDeviceAdapter{dev: dev}, nil
}

func (a *gousbContextAdapter) Close() error {
	if a == nil || a.ctx == nil {
		return nil
	}
	return a.ctx.Close()
}

type gousbDeviceAdapter struct {
	dev *gousb.Device
}

func (a *gousbDeviceAdapter) SerialNumber() (string, error) {
	return a.dev.SerialNumber()
}

func (a *gousbDeviceAdapter) Config(cfgNum int) (usbConfig, error) {
	cfg, err := a.dev.Config(cfgNum)
	if err != nil {
		return nil, err
	}
	return &gousbConfigAdapter{cfg: cfg}, nil
}

func (a *gousbDeviceAdapter) Close() error {
	return a.dev.Close()
}

type gousbConfigAdapter struct {
	cfg *gousb.Config
}

func (a *gousbConfigAdapter) Interface(num, alt int) (usbInterface, error) {
	intf, err := a.cfg.Interface(num, alt)
	if err != nil {
		return nil, err
	}
	return &gousbInterfaceAdapter{intf: intf}, nil
}

func (a *gousbConfigAdapter) Close() error {
	return a.cfg.Close()
}

type gousbInterfaceAdapter struct {
	intf *gousb.Interface
}

func (a *gousbInterfaceAdapter) InEndpoint(epNum int) (usbInEndpoint, error) {
	ep, err := a.intf.InEndpoint(epNum)
	if err != nil {
		return nil, err
	}
	return &gousbInEndpointAdapter{ep: ep}, nil
}

func (a *gousbInterfaceAdapter) OutEndpoint(epNum int) (usbOutEndpoint, error) {
	ep, err := a.intf.OutEndpoint(epNum)
	if err != nil {
		return nil, err
	}
	return &gousbOutEndpointAdapter{ep: ep}, nil
}

func (a *gousbInterfaceAdapter) Close() {
	a.intf.Close()
}

type gousbInEndpointAdapter struct {
	ep *gousb.InEndpoint
}

func (a *gousbInEndpointAdapter) ReadContext(ctx context.Context, buf []byte) (int, error) {
	return a.ep.ReadContext(ctx, buf)
}

type gousbOutEndpointAdapter struct {
	ep *gousb.OutEndpoint
}

func (a *gousbOutEndpointAdapter) WriteContext(ctx context.Context, buf []byte) (int, error) {
	return a.ep.WriteContext(ctx, buf)
}
