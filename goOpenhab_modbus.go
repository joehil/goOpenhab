/*
connect2Doorlock manages the connection to a door lock system by periodically
sending encrypted tags and passwords via MQTT messages.

Parameters:
- secrets: A slice of integers used for encryption.
- tags: A pointer to a slice of strings representing tags to be processed.
- pwds: A pointer to a slice of strings representing passwords to be processed.

The function runs indefinitely, checking every minute if the current minute is
a multiple of 15. If so, it generates a new encryption key, sends a close
command to the door lock, and processes each tag and password by encrypting
them and sending them as MQTT messages. The function uses the current time to
determine if a tag should be processed based on its specified active hours and
days.
*/
package main

import (
	"fmt"
	"log"
	"time"

	"github.com/simonvetter/modbus"
)

var mclient  *modbus.ModbusClient
var err      error

func modbus_tcp() {
	for {
	// for a TCP endpoint
    // (see examples/tls_client.go for TLS usage and options)
    	mclient, err = modbus.NewClient(&modbus.ClientConfiguration{
        	URL:      "tcp://192.168.68.57:9999",
         	Timeout:  1 * time.Second,
     	})

     	if err != nil {
        	log.Println("No connection to modbus-tcp")
      	}

     	err = mclient.Open()
    	if err != nil {
        	log.Println("Error opening modbus-tcp connection")
       	}

     	if err == nil {
      		log.Println("Modbud-tcp started")
      		break
      	} else {
         	time.Sleep(1 * time.Minute)
      	}
	}

	for {
		// read a single 16-bit holding register at address 100
    	var reg16   uint16
     	reg16, err  = mclient.ReadRegister(13, modbus.HOLDING_REGISTER)
      	if err == nil{
     		var mInfo Msginfo
       		hours, minutes, seconds := time.Now().Clock()

      		currentTime := time.Now()
        	tdat := fmt.Sprintf("%04d-%02d-%02d",
         		currentTime.Year(),
           		currentTime.Month(),
             	currentTime.Day())

      		mInfo.Msgdate = tdat
        	mInfo.Msgtime = fmt.Sprintf("%02d:%02d:%02d.000", hours, minutes, seconds)
         	mInfo.Msgevent = "modbus.event"
          	mInfo.Msgobject = "Marstek_power"
           	mInfo.Msgnewstate = fmt.Sprintf("%v", reg16)
            marstek.currPower = int64(reg16)

           	go processRulesInfo(mInfo)
       	}
        time.Sleep(5 * time.Second)

       	reg16, err  = mclient.ReadRegister(16, modbus.HOLDING_REGISTER)
        	if err == nil{
       		var mInfo Msginfo
         	hours, minutes, seconds := time.Now().Clock()

          	currentTime := time.Now()
          	tdat := fmt.Sprintf("%04d-%02d-%02d",
           		currentTime.Year(),
             	currentTime.Month(),
               	currentTime.Day())

        		mInfo.Msgdate = tdat
          	mInfo.Msgtime = fmt.Sprintf("%02d:%02d:%02d.000", hours, minutes, seconds)
           	mInfo.Msgevent = "modbus.event"
            	mInfo.Msgobject = "Marstek_soc"
             	mInfo.Msgnewstate = fmt.Sprintf("%v", reg16)
              marstek.soc = int64(reg16)

             	go processRulesInfo(mInfo)
         	}
          time.Sleep(5 * time.Second)
	}
}
