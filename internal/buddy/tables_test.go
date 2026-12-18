package buddy

import "testing"

// The rarity and species tables are the single definition each tier and
// species is derived from; these tests pin the derived views to the
// values companions have always rolled with.

func TestRarityTableDerivedViews(t *testing.T) {
	wantNames := []string{Common, Uncommon, Rare, Epic, Legendary}
	if len(Rarities) != len(wantNames) {
		t.Fatalf("Rarities = %v, want %v", Rarities, wantNames)
	}
	for i, want := range wantNames {
		if Rarities[i] != want {
			t.Errorf("Rarities[%d] = %q, want %q", i, Rarities[i], want)
		}
	}
	wantWeights := map[string]float64{
		Common: 60, Uncommon: 25, Rare: 10, Epic: 4, Legendary: 1,
	}
	total := 0.0
	for rarity, want := range wantWeights {
		if got := RarityWeights[rarity]; got != want {
			t.Errorf("RarityWeights[%q] = %v, want %v", rarity, got, want)
		}
		total += RarityWeights[rarity]
	}
	if total != 100 {
		t.Errorf("rarity weights sum to %v, want 100", total)
	}
	wantFloors := map[string]int{
		Common: 5, Uncommon: 15, Rare: 25, Epic: 35, Legendary: 50,
	}
	for rarity, want := range wantFloors {
		if got := rarityFloor[rarity]; got != want {
			t.Errorf("rarityFloor[%q] = %d, want %d", rarity, got, want)
		}
	}
}

func TestSpeciesTableDerivedViews(t *testing.T) {
	want := []string{
		"duck", "cat", "ghost", "robot", "owl",
		"blob", "dragon", "penguin", "snail", "mushroom",
		"octopus", "cactus",
	}
	if len(Species) != len(want) {
		t.Fatalf("Species = %v, want %v", Species, want)
	}
	for i, name := range want {
		if Species[i] != name {
			t.Errorf("Species[%d] = %q, want %q", i, Species[i], name)
		}
		frames, ok := sprites[name]
		if !ok || len(frames) == 0 {
			t.Errorf("species %q has no sprite frames", name)
		}
	}
	if len(sprites) != len(want) {
		t.Errorf("sprites holds %d species, want %d", len(sprites), len(want))
	}
}
