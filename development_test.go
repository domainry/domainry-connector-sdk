package connector

import "testing"

func TestDevelopmentBoundary(t *testing.T) {
	p := DevelopmentProjection{Object: "order", Action: "quote", Fields: map[string]any{"amount": 317}}
	ctx, e := WithDevelopmentProjection(t.Context(), p)
	if e != nil {
		t.Fatal(e)
	}
	p.Fields["amount"] = 1
	q, ok := DevelopmentProjectionFromContext(ctx)
	if !ok || q.Fields["amount"] != float64(317) {
		t.Fatal(q)
	}
	s := DevelopmentTarget{Tenant: "org", Actor: "admin", Connection: "one", Object: "order", Record: "rec_1", Fields: map[string]any{"amount": 317, "title": "Demo"}}
	tok := s.Token()
	v, e := ResolveDevelopmentTarget(tok, "org", "admin", "one")
	if e != nil || v.ExternalReference() != s.ExternalReference() || v.Fields["amount"] != float64(317) || v.Fields["title"] != "Demo" {
		t.Fatal(e)
	}
	for _, a := range [][3]string{{"org", "admin", "two"}, {"org", "user", "one"}, {"other", "admin", "one"}} {
		if _, e := ResolveDevelopmentTarget(tok, a[0], a[1], a[2]); e == nil {
			t.Fatal("scope")
		}
	}
}
