package sql

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"

	ports "github.com/linuxfreak003/ballistic-calculator/ports/repository"

	_ "github.com/lib/pq"           // postgres
	_ "github.com/mattn/go-sqlite3" // sqlite3
)

type repo struct {
	db *sql.DB
}

// NewPostgresRepository returns a new postgres repository
func NewPostgresRepository(config *ports.PostgresConfig) (ports.Repository, error) {
	psqlInfo := fmt.Sprintf(
		"host=%s port=%d user=%s "+
			"dbname=%s sslmode=disable",
		config.Host, config.Port, config.User, config.DBName,
	)

	db, err := sql.Open("postgres", psqlInfo)
	if err != nil {
		return nil, err
	}

	if err := InitializeDatabase(db); err != nil {
		return nil, err
	}

	return &repo{
		db: db,
	}, nil
}

// NewSQLiteRepository ...
func NewSQLiteRepository(filename string) (ports.Repository, error) {
	db, err := sql.Open("sqlite3", filename)
	if err != nil {
		return nil, err
	}

	if err := InitializeDatabase(db); err != nil {
		return nil, err
	}

	return &repo{
		db: db,
	}, nil
}

// CreateLoad ...
func (r *repo) CreateLoad(ctx context.Context, load *ports.Load) (int64, error) {
	query := `INSERT INTO loads (
		bullet_caliber,
		bullet_weight,
		bullet_bc_value,
		bullet_bc_drag_func,
		bullet_length,
		muzzle_velocity,
		name
	) VALUES (?,?,?,?,?,?,?);`
	res, err := r.db.ExecContext(ctx, query,
		load.Bullet.Caliber,
		load.Bullet.Weight,
		load.Bullet.BC.Value,
		load.Bullet.BC.DragFunc,
		load.Bullet.Length,
		load.MuzzleVelocity,
		load.Name,
	)
	if err != nil {
		return 0, fmt.Errorf("could not execute query: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("could not get last insert id: %v", err)
	}
	return id, nil
}

const (
	defaultPageSize = 50
	maxPageSize     = 1000
)

func parsePagination(req *ports.ListRequest) (limit uint32, offset uint64, err error) {
	limit = req.GetPageSize()
	if limit == 0 {
		limit = defaultPageSize
	} else if limit > maxPageSize {
		limit = maxPageSize
	}
	if token := req.GetPageToken(); token != "" {
		offset, err = strconv.ParseUint(token, 10, 64)
		if err != nil {
			return 0, 0, fmt.Errorf("invalid page token: %w", err)
		}
	}
	return limit, offset, nil
}

// ListLoads ...
func (r *repo) ListLoads(ctx context.Context, req *ports.ListRequest) ([]*ports.Load, *ports.ListResponse, error) {
	limit, offset, err := parsePagination(req)
	if err != nil {
		return nil, nil, err
	}
	query := `SELECT
		id,
		bullet_caliber,
		bullet_weight,
		bullet_bc_value,
		bullet_bc_drag_func,
		bullet_length,
		muzzle_velocity,
		name
		FROM loads
		ORDER BY id
		LIMIT ? OFFSET ?;`
	rows, err := r.db.QueryContext(ctx, query, limit+1, offset)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	var loads []*ports.Load
	for rows.Next() {
		load := &ports.Load{
			Bullet: &ports.Bullet{
				BC: &ports.Coefficient{},
			},
		}
		if err := rows.Scan(
			&load.LoadId,
			&load.Bullet.Caliber,
			&load.Bullet.Weight,
			&load.Bullet.BC.Value,
			&load.Bullet.BC.DragFunc,
			&load.Bullet.Length,
			&load.MuzzleVelocity,
			&load.Name,
		); err != nil {
			return nil, nil, err
		}
		loads = append(loads, load)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	res := &ports.ListResponse{}
	if len(loads) > int(limit) {
		loads = loads[:limit]
		res.NextPageToken = strconv.FormatUint(offset+uint64(limit), 10)
	}
	return loads, res, nil
}

// GetLoad ...
func (r *repo) GetLoad(ctx context.Context, id int64) (*ports.Load, error) {
	query := `SELECT
		id,
		bullet_caliber,
		bullet_weight,
		bullet_bc_value,
		bullet_bc_drag_func,
		bullet_length,
		muzzle_velocity,
		name
	FROM loads WHERE id = ?;`
	row := r.db.QueryRowContext(ctx, query, id)
	load := &ports.Load{
		Bullet: &ports.Bullet{
			BC: &ports.Coefficient{},
		},
	}
	if err := row.Scan(
		&load.LoadId,
		&load.Bullet.Caliber,
		&load.Bullet.Weight,
		&load.Bullet.BC.Value,
		&load.Bullet.BC.DragFunc,
		&load.Bullet.Length,
		&load.MuzzleVelocity,
		&load.Name,
	); err != nil {
		return nil, fmt.Errorf("could not scan load: %v", err)
	}
	return load, nil
}

// CreateRifle ...
func (r *repo) CreateRifle(ctx context.Context, in *ports.Rifle) (int64, error) {
	query := `INSERT INTO rifles (
		name,
		sight_height,
		barrel_twist,
		twist_direction_left,
		zero_range
	) VALUES (?,?,?,?,?);`
	res, err := r.db.ExecContext(ctx, query,
		in.Name,
		in.SightHeight,
		in.BarrelTwist,
		in.TwistDirectionLeft,
		in.ZeroRange,
	)
	if err != nil {
		return 0, fmt.Errorf("could not execute query: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("could not get last insert id: %v", err)
	}
	return id, nil
}

// ListRifles ...
func (r *repo) ListRifles(ctx context.Context, req *ports.ListRequest) ([]*ports.Rifle, *ports.ListResponse, error) {
	limit, offset, err := parsePagination(req)
	if err != nil {
		return nil, nil, err
	}
	query := `SELECT
		id,
		name,
		sight_height,
		barrel_twist,
		twist_direction_left,
		zero_range
	FROM rifles
	ORDER BY id
	LIMIT ? OFFSET ?;`
	rifles := []*ports.Rifle{}
	rows, err := r.db.QueryContext(ctx, query, limit+1, offset)
	if err != nil {
		return nil, nil, fmt.Errorf("could not execute query: %v", err)
	}
	defer rows.Close()

	for rows.Next() {
		rifle := &ports.Rifle{}
		if err := rows.Scan(
			&rifle.RifleId,
			&rifle.Name,
			&rifle.SightHeight,
			&rifle.BarrelTwist,
			&rifle.TwistDirectionLeft,
			&rifle.ZeroRange,
		); err != nil {
			return nil, nil, fmt.Errorf("could not scan rifle: %v", err)
		}
		rifles = append(rifles, rifle)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, fmt.Errorf("rows error: %v", err)
	}
	res := &ports.ListResponse{}
	if len(rifles) > int(limit) {
		rifles = rifles[:limit]
		res.NextPageToken = strconv.FormatUint(offset+uint64(limit), 10)
	}
	return rifles, res, nil
}

// GetRifle ...
func (r *repo) GetRifle(ctx context.Context, id int64) (*ports.Rifle, error) {
	query := `SELECT
		id,
		name,
		sight_height,
		barrel_twist,
		twist_direction_left,
		zero_range
	FROM rifles WHERE id = ?;`
	row := r.db.QueryRowContext(ctx, query, id)
	rifle := &ports.Rifle{}
	err := row.Scan(
		&rifle.RifleId,
		&rifle.Name,
		&rifle.SightHeight,
		&rifle.BarrelTwist,
		&rifle.TwistDirectionLeft,
		&rifle.ZeroRange,
	)
	if err != nil {
		return nil, fmt.Errorf("could not scan rifle: %v", err)
	}
	return rifle, nil
}

// CreateEnvironment ...
func (r *repo) CreateEnvironment(ctx context.Context, in *ports.Environment) (int64, error) {
	query := `INSERT INTO environments (
		temperature,
		altitude,
		pressure,
		humidity,
		wind_angle,
		wind_speed,
		pressure_is_absolute,
		latitude,
		azimuth,
		name
	) VALUES (?,?,?,?,?,?,?,?,?,?);`
	res, err := r.db.ExecContext(ctx, query,
		in.Temperature,
		in.Altitude,
		in.Pressure,
		in.Humidity,
		in.WindAngle,
		in.WindSpeed,
		in.PressureIsAbsolute,
		in.Latitude,
		in.Azimuth,
		in.Name,
	)
	if err != nil {
		return 0, fmt.Errorf("could not execute query: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("could not get last insert id: %v", err)
	}
	return id, nil
}

// ListEnvironments ...
func (r *repo) ListEnvironments(ctx context.Context, req *ports.ListRequest) ([]*ports.Environment, *ports.ListResponse, error) {
	limit, offset, err := parsePagination(req)
	if err != nil {
		return nil, nil, err
	}
	query := `SELECT
		id,
		temperature,
		altitude,
		pressure,
		humidity,
		wind_angle,
		wind_speed,
		pressure_is_absolute,
		latitude,
		azimuth,
		name
	FROM environments
	ORDER BY id
	LIMIT ? OFFSET ?;`
	environments := []*ports.Environment{}
	rows, err := r.db.QueryContext(ctx, query, limit+1, offset)
	if err != nil {
		return nil, nil, fmt.Errorf("could not execute query: %v", err)
	}
	defer rows.Close()

	for rows.Next() {
		env := &ports.Environment{}
		if err := rows.Scan(
			&env.EnvironmentId,
			&env.Temperature,
			&env.Altitude,
			&env.Pressure,
			&env.Humidity,
			&env.WindAngle,
			&env.WindSpeed,
			&env.PressureIsAbsolute,
			&env.Latitude,
			&env.Azimuth,
			&env.Name,
		); err != nil {
			return nil, nil, fmt.Errorf("could not scan environment: %v", err)
		}
		environments = append(environments, env)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, fmt.Errorf("rows error: %v", err)
	}
	res := &ports.ListResponse{}
	if len(environments) > int(limit) {
		environments = environments[:limit]
		res.NextPageToken = strconv.FormatUint(offset+uint64(limit), 10)
	}
	return environments, res, nil
}

// GetEnvironment ...
func (r *repo) GetEnvironment(ctx context.Context, id int64) (*ports.Environment, error) {
	query := `SELECT
		id,
		temperature,
		altitude,
		pressure,
		humidity,
		wind_angle,
		wind_speed,
		pressure_is_absolute,
		latitude,
		azimuth,
		name
	FROM environments WHERE id = ?;`
	row := r.db.QueryRowContext(ctx, query, id)
	env := &ports.Environment{}
	err := row.Scan(
		&env.EnvironmentId,
		&env.Temperature,
		&env.Altitude,
		&env.Pressure,
		&env.Humidity,
		&env.WindAngle,
		&env.WindSpeed,
		&env.PressureIsAbsolute,
		&env.Latitude,
		&env.Azimuth,
		&env.Name,
	)
	if err != nil {
		return nil, fmt.Errorf("could not scan environment: %v", err)
	}
	return env, nil
}

// CreateScenario ...
func (r *repo) CreateScenario(ctx context.Context, in *ports.Scenario) (int64, error) {
	query := `INSERT INTO scenarios (
		name,
		environment_id,
		rifle_id,
		load_id
	) VALUES (?,?,?,?);`
	res, err := r.db.ExecContext(ctx, query,
		in.Name,
		in.EnvironmentId,
		in.RifleId,
		in.LoadId,
	)
	if err != nil {
		return 0, fmt.Errorf("could not execute query: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("could not get last insert id: %v", err)
	}
	return id, nil
}

// ListScenarios ...
func (r *repo) ListScenarios(ctx context.Context, req *ports.ListRequest) ([]*ports.Scenario, *ports.ListResponse, error) {
	limit, offset, err := parsePagination(req)
	if err != nil {
		return nil, nil, err
	}
	query := `SELECT
		id,
		name,
		environment_id,
		rifle_id,
		load_id
	FROM scenarios
	ORDER BY id
	LIMIT ? OFFSET ?;`
	scenarios := []*ports.Scenario{}
	rows, err := r.db.QueryContext(ctx, query, limit+1, offset)
	if err != nil {
		return nil, nil, fmt.Errorf("could not execute query: %v", err)
	}
	defer rows.Close()

	for rows.Next() {
		s := &ports.Scenario{}
		if err := rows.Scan(
			&s.ScenarioId,
			&s.Name,
			&s.EnvironmentId,
			&s.RifleId,
			&s.LoadId,
		); err != nil {
			return nil, nil, fmt.Errorf("could not scan scenario: %v", err)
		}
		scenarios = append(scenarios, s)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, fmt.Errorf("rows error: %v", err)
	}
	res := &ports.ListResponse{}
	if len(scenarios) > int(limit) {
		scenarios = scenarios[:limit]
		res.NextPageToken = strconv.FormatUint(offset+uint64(limit), 10)
	}
	return scenarios, res, nil
}

// GetScenario ...
func (r *repo) GetScenario(ctx context.Context, id int64) (*ports.Scenario, error) {
	query := `SELECT
		id,
		name,
		environment_id,
		rifle_id,
		load_id
	FROM scenarios
	WHERE id == ?;`
	row := r.db.QueryRowContext(ctx, query, id)
	s := &ports.Scenario{}
	if err := row.Scan(
		&s.ScenarioId,
		&s.Name,
		&s.EnvironmentId,
		&s.RifleId,
		&s.LoadId,
	); err != nil {
		return nil, fmt.Errorf("could not execute query: %v", err)
	}

	return s, nil
}

// GetScenarioDetails fetches a Scenario and its associated Rifle, Environment, and Load in a single JOIN query.
func (r *repo) GetScenarioDetails(ctx context.Context, id int64) (*ports.ScenarioDetails, error) {
	query := `SELECT
		s.id, s.name, s.environment_id, s.rifle_id, s.load_id,
		rf.id, rf.name, rf.sight_height, rf.barrel_twist, rf.twist_direction_left, rf.zero_range,
		e.id, e.temperature, e.altitude, e.pressure, e.humidity, e.wind_angle, e.wind_speed, e.pressure_is_absolute, e.latitude, e.azimuth, e.name,
		l.id, l.bullet_caliber, l.bullet_weight, l.bullet_bc_value, l.bullet_bc_drag_func, l.bullet_length, l.muzzle_velocity, l.name
	FROM scenarios s
	JOIN rifles rf ON s.rifle_id = rf.id
	JOIN environments e ON s.environment_id = e.id
	JOIN loads l ON s.load_id = l.id
	WHERE s.id = ?;`

	s := &ports.Scenario{}
	rf := &ports.Rifle{}
	e := &ports.Environment{}
	l := &ports.Load{
		Bullet: &ports.Bullet{
			BC: &ports.Coefficient{},
		},
	}

	if err := r.db.QueryRowContext(ctx, query, id).Scan(
		&s.ScenarioId, &s.Name, &s.EnvironmentId, &s.RifleId, &s.LoadId,
		&rf.RifleId, &rf.Name, &rf.SightHeight, &rf.BarrelTwist, &rf.TwistDirectionLeft, &rf.ZeroRange,
		&e.EnvironmentId, &e.Temperature, &e.Altitude, &e.Pressure, &e.Humidity, &e.WindAngle, &e.WindSpeed, &e.PressureIsAbsolute, &e.Latitude, &e.Azimuth, &e.Name,
		&l.LoadId, &l.Bullet.Caliber, &l.Bullet.Weight, &l.Bullet.BC.Value, &l.Bullet.BC.DragFunc, &l.Bullet.Length, &l.MuzzleVelocity, &l.Name,
	); err != nil {
		return nil, fmt.Errorf("could not get scenario details: %v", err)
	}

	return &ports.ScenarioDetails{
		Scenario:    s,
		Rifle:       rf,
		Environment: e,
		Load:        l,
	}, nil
}
