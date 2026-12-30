package combatconfig

import "github.com/kagom-project/addons-sdk/addonsettings"

// The addon owns the portable editable attack parameters; the game chooses
// actor/stat bindings and may narrow these bounds.
func SettingsSchema() addonsettings.Schema {
	return addonsettings.Schema{Version: addonsettings.Version, AddonID: "combat", Profile: "combat.rules.v1", Fields: []addonsettings.Field{
		{Key: "cost", Label: "消費EN", Type: "decimal-string", Min: 1, Max: addonsettings.MaxSafeInteger},
		{Key: "damage", Label: "ダメージ", Type: "decimal-string", Min: 1, Max: addonsettings.MaxSafeInteger},
	}}
}
