package main

type Device struct {
	Name         string
	Display_name string
	Location     string
}

type Controller struct {
	DeviceList []Device
}
