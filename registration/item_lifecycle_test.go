package registration

import (
	pb "github.com/kagom-project/addons-sdk/gen/addonv1"
	"google.golang.org/protobuf/proto"
	"testing"
)

func TestCreateConsumeScope(t *testing.T) {
	d := inventoryMove()
	d.CollectionMoveScope = nil
	d.RequiredCapabilities = []string{"collections.read", "collections.create", "collections.consume"}
	d.CollectionCreateScope = []*pb.CollectionReadScope{{ActorBinding: "owner", CollectionSlot: "bag"}}
	d.CollectionConsumeScope = []*pb.CollectionReadScope{{ActorBinding: "owner", CollectionSlot: "storage"}}
	reg, e := Compile("inventory", []string{d.ActionId}, d.RequiredCapabilities, []*pb.ActionDefinition{d})
	if e != nil {
		t.Fatal(e)
	}
	b, e := reg[d.ActionId].BindCollections("actor-a", []byte(`{"item":"ore"}`), nil, map[string]string{"bag": "bag-a", "storage": "box-a"})
	if e != nil {
		t.Fatal(e)
	}
	from, to := CollectionRef{"actor-a", "bag-a"}, CollectionRef{"actor-a", "box-a"}
	if !b.CanCreateCollection(from) || !b.CanConsumeCollection(to) || b.CanCreateCollection(to) || b.CanConsumeCollection(from) || b.CanMoveCollection(from, to) || b.CanCreateCollection(CollectionRef{"foreign", "bag-a"}) {
		t.Fatal(b)
	}
	for _, f := range []func(*pb.ActionDefinition){
		func(a *pb.ActionDefinition) { a.CollectionCreateScope[0].CollectionSlot = "missing" },
		func(a *pb.ActionDefinition) {
			a.RequiredCapabilities = []string{"collections.read", "collections.create"}
		},
		func(a *pb.ActionDefinition) {
			a.CollectionConsumeScope = append(a.CollectionConsumeScope, a.CollectionConsumeScope[0])
		},
	} {
		clone := proto.Clone(d).(*pb.ActionDefinition)
		f(clone)
		if r, e := Compile("inventory", []string{d.ActionId}, d.RequiredCapabilities, []*pb.ActionDefinition{clone}); r != nil || e == nil {
			t.Fatal(r, e)
		}
	}
}
func TestCreateConsumeWire(t *testing.T) {
	plan := &pb.EffectPlan{Mutations: []*pb.Mutation{
		{Operation: &pb.Mutation_CreateItem{CreateItem: &pb.CreateItem{Target: &pb.CollectionRef{ActorId: "a", CollectionId: "bag"}, ItemType: "blade", Quantity: 1}}},
		{Operation: &pb.Mutation_ConsumeItem{ConsumeItem: &pb.ConsumeItem{Source: &pb.CollectionRef{ActorId: "a", CollectionId: "bag"}, Item: &pb.ConsumeItem_InstanceId{InstanceId: "instance-1"}, Quantity: 1}}},
	}}
	raw, e := proto.Marshal(plan)
	if e != nil {
		t.Fatal(e)
	}
	actual := &pb.EffectPlan{}
	if e = proto.Unmarshal(raw, actual); e != nil || !proto.Equal(plan, actual) {
		t.Fatal(actual, e)
	}
}
