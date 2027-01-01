package registration

import (
	pb "github.com/kagom-project/addons-sdk/gen/addonv1"
	"testing"
)

func TestInstanceUpdateScope(t *testing.T) {
	d := inventoryMove()
	d.CollectionMoveScope = nil
	d.CollectionUpdateScope = []*pb.CollectionReadScope{{ActorBinding: "owner", CollectionSlot: "bag"}}
	d.RequiredCapabilities = []string{"collections.read", "collections.update"}
	r, e := Compile("inventory", []string{d.ActionId}, d.RequiredCapabilities, []*pb.ActionDefinition{d})
	if e != nil {
		t.Fatal(e)
	}
	b, e := r[d.ActionId].BindCollections("actor-a", []byte(`{"item":"ore"}`), nil, map[string]string{"bag": "bag-a", "storage": "box-a"})
	if e != nil || !b.CanUpdateCollection(CollectionRef{"actor-a", "bag-a"}) || b.CanUpdateCollection(CollectionRef{"actor-a", "box-a"}) || b.CanUpdateCollection(CollectionRef{"foreign", "bag-a"}) {
		t.Fatal(b, e)
	}
	d.CollectionUpdateScope[0].CollectionSlot = "missing"
	if _, e = Compile("inventory", []string{d.ActionId}, d.RequiredCapabilities, []*pb.ActionDefinition{d}); e == nil {
		t.Fatal("unread scope")
	}
}
