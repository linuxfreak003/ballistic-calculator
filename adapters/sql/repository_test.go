package sql

import (
	"context"
	"testing"

	ports "github.com/linuxfreak003/ballistic-calculator/ports/repository"
)

func newTestRepo(t *testing.T) ports.Repository {
	t.Helper()
	r, err := NewSQLiteRepository(":memory:")
	if err != nil {
		t.Fatalf("NewSQLiteRepository(:memory:) failed: %v", err)
	}
	return r
}

func TestRifleCRUDAndPagination(t *testing.T) {
	ctx := context.Background()
	r := newTestRepo(t)

	for _, name := range []string{"Rifle A", "Rifle B", "Rifle C"} {
		id, err := r.CreateRifle(ctx, &ports.Rifle{
			Name:        name,
			SightHeight: 1.5,
			BarrelTwist: 10,
			ZeroRange:   100,
		})
		if err != nil {
			t.Fatalf("CreateRifle(%s) failed: %v", name, err)
		}
		if id <= 0 {
			t.Fatalf("expected positive id, got %d", id)
		}
	}

	got, err := r.GetRifle(ctx, 2)
	if err != nil {
		t.Fatalf("GetRifle(2) failed: %v", err)
	}
	if got.Name != "Rifle B" {
		t.Errorf("expected Rifle B, got %q", got.Name)
	}

	page1, res1, err := r.ListRifles(ctx, &ports.ListRequest{PageSize: 2})
	if err != nil {
		t.Fatalf("ListRifles page 1 failed: %v", err)
	}
	if len(page1) != 2 || res1.GetNextPageToken() != "2" {
		t.Fatalf("unexpected page 1: len=%d, next=%q", len(page1), res1.GetNextPageToken())
	}

	page2, res2, err := r.ListRifles(ctx, &ports.ListRequest{PageSize: 2, PageToken: res1.GetNextPageToken()})
	if err != nil {
		t.Fatalf("ListRifles page 2 failed: %v", err)
	}
	if len(page2) != 1 || page2[0].Name != "Rifle C" || res2.GetNextPageToken() != "" {
		t.Fatalf("unexpected page 2: len=%d, next=%q", len(page2), res2.GetNextPageToken())
	}
}

func TestScenarioDetailsJoin(t *testing.T) {
	ctx := context.Background()
	r := newTestRepo(t)

	rifleID, err := r.CreateRifle(ctx, &ports.Rifle{
		Name:        "Test Rifle",
		SightHeight: 1.5,
		BarrelTwist: 10,
		ZeroRange:   100,
	})
	if err != nil {
		t.Fatalf("CreateRifle failed: %v", err)
	}

	loadID, err := r.CreateLoad(ctx, &ports.Load{
		Name:           "Test Load",
		MuzzleVelocity: 2700,
		Bullet: &ports.Bullet{
			Caliber: 0.308,
			Weight:  168,
			Length:  1.2,
			BC:      &ports.Coefficient{Value: 0.462, DragFunc: 1},
		},
	})
	if err != nil {
		t.Fatalf("CreateLoad failed: %v", err)
	}

	envID, err := r.CreateEnvironment(ctx, &ports.Environment{
		Name:        "Test Env",
		Temperature: 59,
		Pressure:    29.92,
		Humidity:    0.5,
	})
	if err != nil {
		t.Fatalf("CreateEnvironment failed: %v", err)
	}

	scenarioID, err := r.CreateScenario(ctx, &ports.Scenario{
		Name:          "Test Scenario",
		RifleId:       rifleID,
		LoadId:        loadID,
		EnvironmentId: envID,
	})
	if err != nil {
		t.Fatalf("CreateScenario failed: %v", err)
	}

	details, err := r.GetScenarioDetails(ctx, scenarioID)
	if err != nil {
		t.Fatalf("GetScenarioDetails failed: %v", err)
	}
	if details.Scenario.Name != "Test Scenario" ||
		details.Rifle.Name != "Test Rifle" ||
		details.Load.Name != "Test Load" ||
		details.Environment.Name != "Test Env" {
		t.Errorf("unexpected scenario details: %+v", details)
	}
}
