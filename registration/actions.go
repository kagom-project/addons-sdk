// Package registration defines the first typed Action registration slice.
package registration

import (
	"encoding/json"
	"fmt"
	"regexp"

	"github.com/kagom-project/addons-sdk/actioninput"
	pb "github.com/kagom-project/addons-sdk/gen/addonv1"
	"google.golang.org/protobuf/proto"
)

const RuntimeVersion = "2"

func CombatAction() *pb.ActionDefinition {
	return &pb.ActionDefinition{
		ActionId: "combat.attack", AllowedTriggers: []string{"player"}, ConfigId: "combat.attackRules", SchemaProfile: actioninput.Profile,
		InputSchemaJson:      []byte(`{"type":"object","properties":{"targetActorId":{"type":"string","x-gameType":"actor_ref","minLength":1,"maxLength":128}},"required":["targetActorId"],"additionalProperties":false}`),
		ActorBindings:        []*pb.ActorBindingDefinition{{Name: "source", From: pb.ActorBindingDefinition_REQUEST_SOURCE}, {Name: "target", From: pb.ActorBindingDefinition_INPUT_FIELD, Field: "targetActorId"}},
		StatSlots:            []*pb.StatSlotDefinition{{Name: "costStat", ValueType: "int64"}, {Name: "damageStat", ValueType: "int64"}},
		ReadScope:            []*pb.StatScope{{ActorBinding: "source", StatSlot: "costStat"}, {ActorBinding: "target", StatSlot: "damageStat"}},
		MutationScope:        []*pb.MutationScope{{Operation: "adjust_stat", ActorBinding: "source", StatSlot: "costStat"}, {Operation: "adjust_stat", ActorBinding: "target", StatSlot: "damageStat"}},
		RequiredCapabilities: []string{"stats.read", "stats.adjust"},
	}
}

type Action struct {
	definition *pb.ActionDefinition
	schema     *actioninput.Schema
}
type Binding struct {
	Actors, Stats  map[string]string
	Read, Mutation map[string]bool
	Parameters     []byte
}

func key(actor, stat string) string                 { return actor + "\x00" + stat }
func (b Binding) CanRead(actor, stat string) bool   { return b.Read[key(actor, stat)] }
func (b Binding) CanMutate(actor, stat string) bool { return b.Mutation[key(actor, stat)] }

var identifier = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_.-]{0,127}$`)

func invalid() error { return fmt.Errorf("invalid action registration/binding") }
func unique(values []string) (map[string]bool, error) {
	if len(values) > 64 {
		return nil, invalid()
	}
	out := map[string]bool{}
	for _, s := range values {
		if !identifier.MatchString(s) || out[s] {
			return nil, invalid()
		}
		out[s] = true
	}
	return out, nil
}

// Compile verifies the entire set before returning any registrations.
func Compile(addon string, ids, requested []string, defs []*pb.ActionDefinition) (map[string]*Action, error) {
	declared, err := unique(ids)
	if err != nil || len(ids) == 0 {
		return nil, invalid()
	}
	caps, err := unique(requested)
	if err != nil {
		return nil, err
	}
	if len(defs) != len(ids) {
		return nil, invalid()
	}
	out := map[string]*Action{}
	for _, d := range defs {
		if d == nil || !declared[d.ActionId] || len(d.ActionId) <= len(addon)+1 || d.ActionId[:len(addon)+1] != addon+"." || out[d.ActionId] != nil || !identifier.MatchString(d.ConfigId) || d.CollectionDependency {
			return nil, invalid()
		}
		// This slice supports Player actions and individual get dependencies.
		if len(d.AllowedTriggers) != 1 || d.AllowedTriggers[0] != "player" {
			return nil, invalid()
		}
		required, err := unique(d.RequiredCapabilities)
		if err != nil {
			return nil, err
		}
		for cap := range required {
			if !caps[cap] {
				return nil, invalid()
			}
		}
		if !required["stats.read"] || !required["stats.adjust"] {
			return nil, invalid()
		}
		schema, err := actioninput.Compile(d.SchemaProfile, d.InputSchemaJson)
		if err != nil {
			return nil, err
		}
		bindings, slots := map[string]bool{}, map[string]bool{}
		if len(d.ActorBindings) == 0 || len(d.ActorBindings) > 16 || len(d.StatSlots) == 0 || len(d.StatSlots) > 16 || len(d.ReadScope) > 64 || len(d.MutationScope) > 64 {
			return nil, invalid()
		}
		for _, b := range d.ActorBindings {
			if b == nil || !identifier.MatchString(b.Name) || bindings[b.Name] {
				return nil, invalid()
			}
			bindings[b.Name] = true
			switch b.From {
			case pb.ActorBindingDefinition_REQUEST_SOURCE:
				if b.Field != "" {
					return nil, invalid()
				}
			case pb.ActorBindingDefinition_INPUT_FIELD:
				if !schema.IsActorField(b.Field) {
					return nil, invalid()
				}
			default:
				return nil, invalid()
			}
		}
		for _, s := range d.StatSlots {
			if s == nil || !identifier.MatchString(s.Name) || slots[s.Name] || s.ValueType != "int64" {
				return nil, invalid()
			}
			slots[s.Name] = true
		}
		reads, mutations := map[string]bool{}, map[string]bool{}
		for _, r := range d.ReadScope {
			if r == nil || !bindings[r.ActorBinding] || !slots[r.StatSlot] || reads[key(r.ActorBinding, r.StatSlot)] {
				return nil, invalid()
			}
			reads[key(r.ActorBinding, r.StatSlot)] = true
		}
		for _, m := range d.MutationScope {
			if m == nil || m.Operation != "adjust_stat" || !bindings[m.ActorBinding] || !slots[m.StatSlot] || mutations[key(m.ActorBinding, m.StatSlot)] || !reads[key(m.ActorBinding, m.StatSlot)] {
				return nil, invalid()
			}
			mutations[key(m.ActorBinding, m.StatSlot)] = true
		}
		out[d.ActionId] = &Action{definition: proto.Clone(d).(*pb.ActionDefinition), schema: schema}
	}
	return out, nil
}

// Bind is called by Core with its authenticated source and published Stat map.
func (a *Action) Bind(source string, parameters []byte, stats map[string]string) (Binding, error) {
	normal, err := a.schema.Normalize(parameters)
	if err != nil {
		return Binding{}, err
	}
	var input map[string]any
	if json.Unmarshal(normal, &input) != nil {
		return Binding{}, invalid()
	}
	b := Binding{Actors: map[string]string{}, Stats: map[string]string{}, Read: map[string]bool{}, Mutation: map[string]bool{}, Parameters: normal}
	for _, def := range a.definition.ActorBindings {
		id := source
		if def.From == pb.ActorBindingDefinition_INPUT_FIELD {
			id, _ = input[def.Field].(string)
		}
		if !identifier.MatchString(id) {
			return Binding{}, invalid()
		}
		b.Actors[def.Name] = id
	}
	if len(stats) != len(a.definition.StatSlots) {
		return Binding{}, invalid()
	}
	for _, def := range a.definition.StatSlots {
		id := stats[def.Name]
		if !identifier.MatchString(id) {
			return Binding{}, invalid()
		}
		b.Stats[def.Name] = id
	}
	for _, s := range a.definition.ReadScope {
		b.Read[key(b.Actors[s.ActorBinding], b.Stats[s.StatSlot])] = true
	}
	for _, s := range a.definition.MutationScope {
		b.Mutation[key(b.Actors[s.ActorBinding], b.Stats[s.StatSlot])] = true
	}
	return b, nil
}
func (a *Action) Required() []string {
	return append([]string(nil), a.definition.RequiredCapabilities...)
}
func (a *Action) ConfigID() string { return a.definition.ConfigId }
func (a *Action) InputSchema() (string, []byte) {
	return a.definition.SchemaProfile, append([]byte(nil), a.definition.InputSchemaJson...)
}
func (a *Action) Definition() *pb.ActionDefinition {
	return proto.Clone(a.definition).(*pb.ActionDefinition)
}
