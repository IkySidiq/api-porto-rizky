package set

import "testing"

func TestValidateUpsertRequestIcon(t *testing.T) {
	for _, value := range []string{"code", "cloud", "cpu", "globe", "zap", "pliers", "gear", "wrench", "database", "terminal"} {
		_, _, selected, err := validateUpsertRequest(UpsertTechnologyRequest{
			Name: "Tools", Data: []string{"Go"}, Icon: &value,
		})
		if err != nil || selected == nil || *selected != value {
			t.Fatalf("icon %q: selected=%v err=%v", value, selected, err)
		}
	}

	valid := "cloud"
	name, data, icon, err := validateUpsertRequest(UpsertTechnologyRequest{
		Name: "Data & Cloud", Data: []string{"Redis"}, Icon: &valid,
	})
	if err != nil || name != "Data & Cloud" || len(data) != 1 || icon == nil || *icon != valid {
		t.Fatalf("valid icon: name=%q data=%v icon=%v err=%v", name, data, icon, err)
	}

	invalid := "unknown"
	if _, _, _, err := validateUpsertRequest(UpsertTechnologyRequest{
		Name: "Data & Cloud", Data: []string{"Redis"}, Icon: &invalid,
	}); err == nil {
		t.Fatal("expected invalid icon to be rejected")
	}

	if _, _, icon, err := validateUpsertRequest(UpsertTechnologyRequest{
		Name: "Legacy", Data: []string{"Go"},
	}); err != nil || icon != nil {
		t.Fatalf("omitted icon: icon=%v err=%v", icon, err)
	}
}
