package booking

import (
	"context"
	"errors"
	"strings"
	"testing"

	"form/internal/models"
)

func TestValidateSellerNormalizes(t *testing.T) {
	x := &models.BookingSeller{Name: "  Ana  ", Email: " ana@x.com ", PipedriveUserID: 3,
		Hours: Hours{"1": {{"13:00", "18:00"}, {"09:00", "12:00"}}, "2": {}}}
	if errs := ValidateSeller(x); len(errs) != 0 {
		t.Fatal(errs)
	}
	if x.Name != "Ana" || x.Email != "ana@x.com" || x.Hours["1"][0][0] != "09:00" {
		t.Fatalf("not normalized: %+v", x)
	}
	if _, has := x.Hours["2"]; has {
		t.Fatal("an empty day must be dropped")
	}
	for name, bad := range map[string]models.BookingSeller{
		"name too long": {Name: strings.Repeat("a", 121), Email: "a@x.com", PipedriveUserID: 1},
		"display name":  {Name: "A", Email: "Ana <a@x.com>", PipedriveUserID: 1},
		"overlap":       {Name: "A", Email: "a@x.com", PipedriveUserID: 1, Hours: Hours{"1": {{"09:00", "12:00"}, {"11:59", "13:00"}}}},
	} {
		if errs := ValidateSeller(&bad); len(errs) == 0 {
			t.Fatalf("%s accepted", name)
		}
	}
	touching := &models.BookingSeller{Name: "A", Email: "a@x.com", PipedriveUserID: 1, Hours: Hours{"1": {{"09:00", "12:00"}, {"12:00", "13:00"}}}}
	if errs := ValidateSeller(touching); len(errs) != 0 {
		t.Fatalf("back to back periods must be allowed: %v", errs)
	}
}

func TestSellersAndSetupAgainstTheDatabase(t *testing.T) {
	e := newEnv(t, 2)
	ctx := context.Background()
	dup := &models.BookingSeller{Name: "Dup", Email: "d@x.com", PipedriveUserID: 10, Hours: Hours{}, Active: true}
	if err := e.svc.CreateSeller(ctx, e.company, dup); !errors.Is(err, ErrDuplicate) {
		t.Fatalf("err = %v", err)
	}
	// Deleted sellers disappear from the setup.
	if deactivated, err := e.svc.DeleteSeller(ctx, e.company, e.sellers[1].ID); err != nil || deactivated {
		t.Fatal(deactivated, err)
	}
	cfg, err := e.svc.GetConfig(ctx, e.formID, e.company)
	if err != nil || len(cfg.SellerIDs) != 1 || cfg.SellerIDs[0] != e.sellers[0].ID {
		t.Fatalf("%+v %v", cfg, err)
	}
	// Another company's sellers cannot be used.
	other := newEnv(t, 1)
	bad := *cfg
	bad.SellerIDs = []string{other.sellers[0].ID}
	if errs, err := e.svc.ValidateConfig(ctx, e.company, &bad); err != nil || len(errs) != 1 || !strings.HasPrefix(errs[0], "booking.seller_ids:") {
		t.Fatalf("%v %v", errs, err)
	}
	// Google is a problem only until the company is allowed.
	if p, _ := e.svc.Problems(ctx, e.formID, e.company); strings.Join(p, ",") != "google_off" {
		t.Fatalf("problems = %v", p)
	}
	e.withGoogle(false)
	if p, _ := e.svc.Problems(ctx, e.formID, e.company); len(p) != 0 {
		t.Fatalf("problems = %v", p)
	}
}
