package main

import (
	"fmt"
	"log"
	"time"

	"github.com/simonvetter/modbus"
)

func modbus_tcp() {
	var mclient  *modbus.ModbusClient
	var err error
	var counter int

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

	counter = 0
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
            counter++
       	}

        if counter == 12 {
            var solin uint16 = 0
           	hours, minutes, seconds := time.Now().Clock()
            currentTime := time.Now()
            tdat := fmt.Sprintf("%04d-%02d-%02d",
            currentTime.Year(),
            currentTime.Month(),
            currentTime.Day())

           	reg16, err  = mclient.ReadRegister(16, modbus.HOLDING_REGISTER)
        	if err == nil {
       			var mInfo Msginfo
           		mInfo.Msgdate = tdat
            	mInfo.Msgtime = fmt.Sprintf("%02d:%02d:%02d.000", hours, minutes, seconds)
            	mInfo.Msgevent = "modbus.event"
             	mInfo.Msgobject = "Marstek_soc"
              	mInfo.Msgnewstate = fmt.Sprintf("%v", reg16)
               	marstek.soc = int64(reg16)
               	go processRulesInfo(mInfo)
               	time.Sleep(1 * time.Second)
        	}

        	reg16, err  = mclient.ReadRegister(3, modbus.HOLDING_REGISTER)
         	solin += reg16
         	time.Sleep(1 * time.Second)
         	reg16, err  = mclient.ReadRegister(6, modbus.HOLDING_REGISTER)
          	solin += reg16
          	time.Sleep(1 * time.Second)
          	reg16, err  = mclient.ReadRegister(9, modbus.HOLDING_REGISTER)
           	solin += reg16
           	time.Sleep(1 * time.Second)
           	reg16, err  = mclient.ReadRegister(12, modbus.HOLDING_REGISTER)
            solin += reg16
           	if err == nil {
    			var mInfo Msginfo
        		mInfo.Msgdate = tdat
         		mInfo.Msgtime = fmt.Sprintf("%02d:%02d:%02d.000", hours, minutes, seconds)
          		mInfo.Msgevent = "modbus.event"
           		mInfo.Msgobject = "Marstek_solarPower"
            	mInfo.Msgnewstate = fmt.Sprintf("%v", solin)
            	marstek.solarPower = int64(solin)
            	go processRulesInfo(mInfo)
            	time.Sleep(1 * time.Second)
           	}
            counter = 0
        } else {
        	time.Sleep(5 * time.Second)
		}
	}
}
