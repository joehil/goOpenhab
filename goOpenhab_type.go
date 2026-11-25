package main

import (
	"time"

	"github.com/patrickmn/go-cache"
)

type Msginfo struct {
	Msgdate     string
	Msgtime     string
	Msgevent    string
	Msgobjtype  string
	Msgobject   string
	Msgoldstate string
	Msgnewstate string
}

type Msgwarn struct {
	Msgdate  string
	Msgtime  string
	Msgevent string
	Msgtext  string
}

type Mqttparms struct {
	Topic   string
	Message string
}

type Requestin struct {
	Node  string
	Item  string
	Value string
	Data  string
}

type Generalvars struct {
	Pers              *cache.Cache
	Telegram          chan string
	Tbtoken           string
	Chatid            int64
	Mqttmsg           chan Mqttparms
	Mqttbroker        string
	Resturl           string
	Resttoken         string
	Getin             chan Requestin
	Getout            chan string
	Postin            chan Requestin
	PVurl             string
	PVApiToken        string
	PVlongitude       string
	PVlatitude        string
	PVdeclination     string
	PVazimuth         string
	PVkw              string
	machineNet        string
	localNet          string
	interNet          string
	MMuserid          string
	MMpassw           string
	MMcountry         string
	MMpostcode        string
	matrix_homeserver string
	matrix_username   string
	matrix_password   string
	matrix_roomID     string
}

type Timevars struct {
	hour      int
	minute    int
	second    int
	day       int
	month     time.Month
	year      int
	weekday   time.Weekday
	yearday   int
	dayminute int
}

type Zendure struct {
	soc             int64
	packInputPower  int64
	outputPackPower int64
	outputHomePower int64
	solarInputPower int64
}

type Marstek struct {
	soc				int64
	currPower		int64
	solarPower		int64
}

type HEMS struct {
	currPower       int64
	currPrice       float64
	batKellerPrice  float64
	batGaragePrice  float64
	batBalkonPrice  float64
	batKellerActive bool
	batGarageActive bool
	batBalkonActive bool
	batGarageEmergency bool
	batBalkonEmergency bool
	batGarageEmergencyPower int64
	batBalkonEmergencyPower int64
}

type TEMP struct {
	rollSeiteSchatten bool
	rollSchalteraktiv bool
	omaDuschen bool
}

type PVANLAGE struct {
	tag float64
	monat float64
	jahr float64
	o_tag float64
	o_monat float64
	o_jahr float64
	d_monat float64
	d_jahr float64
}
