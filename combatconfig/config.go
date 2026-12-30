// Package combatconfig is the legacy configured-combat wire contract.
// New generic contracts should use configjson and addonsettings; this package
// remains for wire compatibility while the combat-specific definition moves.
package combatconfig

import (
	"fmt"
	"github.com/kagom-project/addons-sdk/configjson"
)

type Integer = configjson.Integer

func Decode(raw []byte, dst any) error          { return configjson.Decode(raw, dst) }
func Require(raw []byte, names ...string) error { return configjson.Require(raw, names...) }

type Rules struct {
	Profile     string  `json:"profile"`
	EnergyStat  string  `json:"energyStat"`
	HealthStat  string  `json:"healthStat"`
	EnergyFloor Integer `json:"energyFloor"`
	HealthFloor Integer `json:"healthFloor"`
	Cost        Integer `json:"cost"`
	Damage      Integer `json:"damage"`
}

func (r Rules) Validate() error {
	if r.Profile != "combat.rules.v1" || r.EnergyStat == "" || r.HealthStat == "" || r.EnergyStat == r.HealthStat || r.EnergyFloor < 0 || r.HealthFloor < 0 || r.Cost <= 0 || r.Damage <= 0 {
		return fmt.Errorf("invalid combat rules")
	}
	return nil
}
