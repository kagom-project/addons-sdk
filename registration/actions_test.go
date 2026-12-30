package registration

import (
	pb "github.com/kagom-project/addons-sdk/gen/addonv1"
	"testing"
)

func TestRegistrationAllOrNothingAndScope(t *testing.T) {
	requested := []string{"stats.read", "stats.adjust"}
	for name, change := range map[string]func(*pb.ActionDefinition){
		"foreign owner":          func(a *pb.ActionDefinition) { a.ActionId = "other.attack" },
		"unknown binding":        func(a *pb.ActionDefinition) { a.ReadScope[0].ActorBinding = "third" },
		"unknown slot":           func(a *pb.ActionDefinition) { a.MutationScope[0].StatSlot = "score" },
		"wrong operation":        func(a *pb.ActionDefinition) { a.MutationScope[0].Operation = "delete_actor" },
		"unrequested cap":        func(a *pb.ActionDefinition) { a.RequiredCapabilities = append(a.RequiredCapabilities, "admin") },
		"unknown profile":        func(a *pb.ActionDefinition) { a.SchemaProfile = "unknown" },
		"untyped reference":      func(a *pb.ActionDefinition) { a.ActorBindings[1].Field = "missing" },
		"duplicate":              func(a *pb.ActionDefinition) { a.StatSlots = append(a.StatSlots, a.StatSlots[0]) },
		"collection unsupported": func(a *pb.ActionDefinition) { a.CollectionDependency = true },
	} {
		t.Run(name, func(t *testing.T) {
			a := CombatAction()
			change(a)
			result, err := Compile("combat", []string{"combat.attack"}, requested, []*pb.ActionDefinition{a})
			if err == nil || result != nil {
				t.Fatal("partially registered", result, err)
			}
		})
	}
	a := CombatAction()
	registry, err := Compile("combat", []string{"combat.attack"}, requested, []*pb.ActionDefinition{a})
	if err != nil {
		t.Fatal(err)
	}
	// Caller cannot mutate a registered definition after validation.
	a.ReadScope[0].ActorBinding = "third"
	b, err := registry["combat.attack"].Bind("actor-A", []byte(`{"targetActorId":"actor-B"}`), map[string]string{"costStat": "game.en", "damageStat": "game.hp"})
	if err != nil || !b.CanRead("actor-A", "game.en") || !b.CanMutate("actor-B", "game.hp") || b.CanMutate("actor-B", "game.en") || b.CanRead("third", "game.hp") {
		t.Fatal(b, err)
	}
}
