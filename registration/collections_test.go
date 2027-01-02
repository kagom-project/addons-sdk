package registration

import (
	"github.com/kagom-project/addons-sdk/actioninput"
	pb "github.com/kagom-project/addons-sdk/gen/addonv1"
	"google.golang.org/protobuf/proto"
	"testing"
)

func inventoryMove() *pb.ActionDefinition {
	return &pb.ActionDefinition{
		ActionId: "inventory.move", AllowedTriggers: []string{"player"}, ConfigId: "inventory.moveRules", SchemaProfile: actioninput.Profile,
		InputSchemaJson:      []byte(`{"type":"object","properties":{"item":{"type":"string","minLength":1,"maxLength":128}},"required":["item"],"additionalProperties":false}`),
		ActorBindings:        []*pb.ActorBindingDefinition{{Name: "owner", From: pb.ActorBindingDefinition_REQUEST_SOURCE}},
		CollectionSlots:      []*pb.CollectionSlotDefinition{{Name: "bag"}, {Name: "storage"}},
		CollectionReadScope:  []*pb.CollectionReadScope{{ActorBinding: "owner", CollectionSlot: "bag"}, {ActorBinding: "owner", CollectionSlot: "storage"}},
		CollectionMoveScope:  []*pb.CollectionMoveScope{{SourceActorBinding: "owner", SourceCollectionSlot: "bag", TargetActorBinding: "owner", TargetCollectionSlot: "storage"}},
		RequiredCapabilities: []string{"collections.read", "collections.move"},
	}
}
func TestCollectionScope(t *testing.T) {
	d := inventoryMove()
	registered, e := Compile("inventory", []string{d.ActionId}, d.RequiredCapabilities, []*pb.ActionDefinition{d})
	if e != nil {
		t.Fatal(e)
	}
	a := registered[d.ActionId]
	raw := []byte(`{"item":"ore"}`)
	// The legacy binding path must fail closed for new actions.
	if _, e = a.Bind("owner-a", raw, nil); e == nil {
		t.Fatal("old binding bypassed new slots")
	}
	b, e := a.BindCollections("owner-a", raw, nil, map[string]string{"bag": "bag-red", "storage": "chest-blue"})
	if e != nil {
		t.Fatal(e)
	}
	from, to := CollectionRef{"owner-a", "bag-red"}, CollectionRef{"owner-a", "chest-blue"}
	if !b.CanReadCollection(from) || !b.CanReadCollection(to) || !b.CanMoveCollection(from, to) || b.CanMoveCollection(to, from) || b.CanReadCollection(CollectionRef{"other", "bag-red"}) || b.CanMutate("owner-a", "gold") {
		t.Fatal(b)
	}
	for _, slots := range []map[string]string{{"bag": "bag-red"}, {"bag": "bag-red", "storage": "bag-red"}, {"bag": "bag-red", "storage": "bad key"}, {"bag": "bag-red", "storage": "chest-blue", "extra": "foo"}} {
		if _, e = a.BindCollections("owner-a", raw, nil, slots); e == nil {
			t.Fatal("invalid slots", slots)
		}
	}
	// The input schema prohibits additional client bindings.
	if _, e = a.BindCollections("owner-a", []byte(`{"item":"ore","storage":"attacker"}`), nil, map[string]string{"bag": "bag-red", "storage": "chest-blue"}); e == nil {
		t.Fatal("forged binding")
	}
}
func TestCollectionRegistrationRejects(t *testing.T) {
	for name, change := range map[string]func(*pb.ActionDefinition){
		"missing read cap":    func(d *pb.ActionDefinition) { d.RequiredCapabilities = []string{"collections.move"} },
		"missing move cap":    func(d *pb.ActionDefinition) { d.RequiredCapabilities = []string{"collections.read"} },
		"unknown slot":        func(d *pb.ActionDefinition) { d.CollectionMoveScope[0].TargetCollectionSlot = "absent" },
		"no destination read": func(d *pb.ActionDefinition) { d.CollectionReadScope = d.CollectionReadScope[:1] },
		"actor scope":         func(d *pb.ActionDefinition) { d.CollectionReadScope[0].ActorBinding = "other" },
		"duplicate slot":      func(d *pb.ActionDefinition) { d.CollectionSlots = append(d.CollectionSlots, d.CollectionSlots[0]) },
		"duplicate route": func(d *pb.ActionDefinition) {
			d.CollectionMoveScope = append(d.CollectionMoveScope, d.CollectionMoveScope[0])
		},
		"self route": func(d *pb.ActionDefinition) { d.CollectionMoveScope[0].TargetCollectionSlot = "bag" },
	} {
		t.Run(name, func(t *testing.T) {
			d := inventoryMove()
			change(d)
			r, e := Compile("inventory", []string{d.ActionId}, []string{"collections.read", "collections.move"}, []*pb.ActionDefinition{d})
			if e == nil || r != nil {
				t.Fatal(r, e)
			}
		})
	}
}
func TestMixedEffectWireRoundTrip(t *testing.T) {
	plan := &pb.EffectPlan{Mutations: []*pb.Mutation{
		{Operation: &pb.Mutation_AdjustStat{AdjustStat: &pb.AdjustStat{ActorId: "a", StatId: "gold", Delta: -10}}},
		{Operation: &pb.Mutation_MoveItem{MoveItem: &pb.MoveItem{Source: &pb.CollectionRef{ActorId: "a", CollectionId: "bag"}, Target: &pb.CollectionRef{ActorId: "a", CollectionId: "equipment"}, Item: &pb.MoveItem_InstanceId{InstanceId: "unique-sword"}, Quantity: 1}}},
	}}
	raw, e := proto.Marshal(plan)
	if e != nil {
		t.Fatal(e)
	}
	actual := &pb.EffectPlan{}
	if e = proto.Unmarshal(raw, actual); e != nil || !proto.Equal(actual, plan) {
		t.Fatal(actual, e)
	}
}
