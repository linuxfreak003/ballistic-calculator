package domain

import (
	"context"
	"testing"

	"github.com/linuxfreak003/ballistic-calculator/adapters/sql"
	"github.com/linuxfreak003/ballistic-calculator/pb"
)

func newTestService(t *testing.T) *Service {
	t.Helper()
	repo, err := sql.NewSQLiteRepository(":memory:")
	if err != nil {
		t.Fatalf("NewSQLiteRepository failed: %v", err)
	}
	return NewService(repo)
}

func TestCreateLoadValidation(t *testing.T) {
	svc := newTestService(t)
	_, err := svc.CreateLoad(context.Background(), &pb.CreateLoadRequest{
		Load: &pb.Load{
			Name:           "Invalid",
			MuzzleVelocity: 0,
		},
	})
	if err == nil {
		t.Fatal("expected error when muzzle velocity is 0, got nil")
	}
}

func TestSolveAndSolveTable(t *testing.T) {
	ctx := context.Background()
	svc := newTestService(t)

	rifleRes, err := svc.CreateRifle(ctx, &pb.CreateRifleRequest{
		Rifle: &pb.Rifle{
			Name:        "308 Bolt",
			SightHeight: 1.5,
			BarrelTwist: 10,
			ZeroRange:   100,
		},
	})
	if err != nil {
		t.Fatalf("CreateRifle failed: %v", err)
	}

	loadRes, err := svc.CreateLoad(ctx, &pb.CreateLoadRequest{
		Load: &pb.Load{
			Name:           "168gr Match",
			MuzzleVelocity: 2650,
			Bullet: &pb.Bullet{
				Caliber: 0.308,
				Weight:  168,
				Length:  1.2,
				Bc:      &pb.BallisticCoefficient{Value: 0.462},
			},
		},
	})
	if err != nil {
		t.Fatalf("CreateLoad failed: %v", err)
	}

	envRes, err := svc.CreateEnvironment(ctx, &pb.CreateEnvironmentRequest{
		Environment: &pb.Environment{
			Name:        "Standard",
			Temperature: 59,
			Pressure:    29.92,
			Humidity:    0.5,
		},
	})
	if err != nil {
		t.Fatalf("CreateEnvironment failed: %v", err)
	}

	scenRes, err := svc.CreateScenario(ctx, &pb.CreateScenarioRequest{
		Scenario: &pb.Scenario{
			Name:          "Range Day",
			RifleId:       rifleRes.Rifle.RifleId,
			LoadId:        loadRes.Load.LoadId,
			EnvironmentId: envRes.Environment.EnvironmentId,
		},
	})
	if err != nil {
		t.Fatalf("CreateScenario failed: %v", err)
	}

	solveRes, err := svc.Solve(ctx, &pb.SolveRequest{
		ScenarioId: scenRes.Scenario.ScenarioId,
		Range:      500,
	})
	if err != nil {
		t.Fatalf("Solve failed: %v", err)
	}
	if solveRes.GetSolution().GetRange() != 500 {
		t.Errorf("expected range 500, got %d", solveRes.GetSolution().GetRange())
	}

	tableRes, err := svc.SolveTable(ctx, &pb.SolveTableRequest{
		ScenarioId: scenRes.Scenario.ScenarioId,
		MaxRange:   300,
		Increment:  100,
	})
	if err != nil {
		t.Fatalf("SolveTable failed: %v", err)
	}
	if len(tableRes.GetSolutions()) == 0 {
		t.Fatal("expected non-empty SolveTable solutions")
	}
}
