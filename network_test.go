package envguard

import "testing"

func TestIPRule(t *testing.T) {
	spec := Spec{Variables: map[string]Rule{"BIND_ADDR": {Type: "ip"}}}
	for _, value := range []string{"127.0.0.1", "::1", "2001:db8::1", "fe80::1%lo0"} {
		lookup := func(string) (string, bool) { return value, true }
		if got := Validate(spec, lookup); len(got) != 0 {
			t.Errorf("Validate(%q) = %#v, want valid IP", value, got)
		}
	}
	for _, value := range []string{"localhost", "127.0.0.1:8080", "300.1.1.1", "10.0.0.0/8"} {
		lookup := func(string) (string, bool) { return value, true }
		if got := Validate(spec, lookup); len(got) != 1 {
			t.Errorf("Validate(%q) = %#v, want IP violation", value, got)
		}
	}
}

func TestCIDRRule(t *testing.T) {
	spec := Spec{Variables: map[string]Rule{"ALLOWED_NETWORK": {Type: "cidr"}}}
	for _, value := range []string{"10.0.0.0/8", "192.168.1.25/24", "2001:db8::/32"} {
		lookup := func(string) (string, bool) { return value, true }
		if got := Validate(spec, lookup); len(got) != 0 {
			t.Errorf("Validate(%q) = %#v, want valid CIDR", value, got)
		}
	}
	for _, value := range []string{"10.0.0.1", "10.0.0.0/33", "2001:db8::/129"} {
		lookup := func(string) (string, bool) { return value, true }
		if got := Validate(spec, lookup); len(got) != 1 {
			t.Errorf("Validate(%q) = %#v, want CIDR violation", value, got)
		}
	}
}
