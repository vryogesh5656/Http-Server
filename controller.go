package main

import (
	"fmt"
	"log"
)

func (c *Controller) GetDeviceByID(name string) (*Device, error) {
	log.Println("Fetching device with name:", name)
	for _, device := range c.DeviceList {
		log.Println("Checking device with ID:", device.Name)
		if device.Name == name {
			return &device, nil
		}
	}
	return nil, nil
}

func (c *Controller) AddDevice(device Device) {
	c.DeviceList = append(c.DeviceList, device)
}

func (c *Controller) ListDevices() []Device {
	return c.DeviceList
}

func (c *Controller) DeleteDeviceByID(name string) error {
	for i, device := range c.DeviceList {
		if device.Name == name {
			c.DeviceList = append(c.DeviceList[:i], c.DeviceList[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("Device Not found")
}

func NewController() *Controller {
	return &Controller{
		DeviceList: []Device{},
	}
}
