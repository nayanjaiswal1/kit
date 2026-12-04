package authtoken

import "testing"

func TestSuccessorDeterministicAndKeyed(t *testing.T) {
	a, ah := Successor("secret", "parent")
	b, bh := Successor("secret", "parent")
	if a != b || ah != bh || ah != Hash(a) {
		t.Fatalf("successor not deterministic: %s/%s vs %s/%s", a, ah, b, bh)
	}
	if c, _ := Successor("secret", "other"); c == a {
		t.Fatal("different parents derived the same successor")
	}
	if d, _ := Successor("other-secret", "parent"); d == a {
		t.Fatal("successor does not depend on the secret")
	}
}

func TestCSRFSignature(t *testing.T) {
	tok := NewCSRF("secret")
	if !ValidCSRF("secret", tok) {
		t.Fatal("own token rejected")
	}
	for _, bad := range []string{"", "abc", "abc.", ".sig", tok + "0"} {
		if ValidCSRF("secret", bad) {
			t.Errorf("accepted %q", bad)
		}
	}
	if ValidCSRF("other-secret", tok) {
		t.Fatal("token signed with another secret accepted")
	}

	succ, _ := Successor("secret", "rnd")
	if ValidCSRF("secret", "rnd."+succ) {
		t.Fatal("successor MAC accepted as a CSRF signature")
	}
}
