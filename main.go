package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	Controller := NewController()

	r.GET("/devices", func(c *gin.Context) {
		devices := Controller.ListDevices()
		c.JSON(http.StatusOK, devices)
	})

	r.POST("/devices", func(c *gin.Context) {
		var newDevice Device
		if err := c.ShouldBindJSON(&newDevice); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		Controller.AddDevice(newDevice)
		c.JSON(http.StatusOK, newDevice)
	})

	r.GET("/devices/:name", func(c *gin.Context) {
		nameParam := c.Param("name")
		var name string
		_, err := fmt.Sscanf(nameParam, "%v", &name)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Device ID!"})
			return
		}
		device, err := Controller.GetDeviceByID(name)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err})
			return
		}
		if device == nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Device not Found!"})
			return
		}
		c.JSON(http.StatusOK, device)
	})

	r.DELETE("devices/:name", func(c *gin.Context) {
		nameParam := c.Param("name")
		var name string
		_, err := fmt.Sscanf(nameParam, "%v", &name)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Device ID!"})
			return
		}
	})

	if err := r.Run(); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}

}
