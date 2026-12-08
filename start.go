package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"entdemo/ent"
	"entdemo/ent/car"
	"entdemo/ent/group"
	"entdemo/ent/user"

	_ "github.com/mattn/go-sqlite3"
)

func CreateUser(ctx context.Context, client *ent.Client) (*ent.User, error) {
	michael, err := client.User.
		Create().
		SetAge(30).
		SetName("Michael").
		Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed creating user: %w", err)
	}
	log.Println("user was created: ", michael)
	return michael, nil
}

func QueryUser(ctx context.Context, client *ent.Client) (*ent.User, error) {
	michael, err := client.User.
		Query().
		Where(user.Name("Michael")).
		Only(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed querying user: %w", err)
	}
	log.Println("user returned: ", michael)
	return michael, nil
}

func CreateCars(ctx context.Context, client *ent.Client) (*ent.User, error) {
	// Create a new car with model "Tesla".
	tesla, err := client.Car.
		Create().
		SetModel("Tesla").
		SetRegisteredAt(time.Now()).
		Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed creating car: %w", err)
	}
	log.Println("car was created: ", tesla)

	// Create a new car with model "Ford".
	ford, err := client.Car.
		Create().
		SetModel("Ford").
		SetRegisteredAt(time.Now()).
		Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed creating car: %w", err)
	}
	log.Println("car was created: ", ford)

	// Create a new user, and add it the 2 cars.
	john, err := client.User.
		Create().
		SetAge(30).
		SetName("John").
		AddCars(tesla, ford).
		Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed creating user: %w", err)
	}
	log.Println("user was created: ", john)
	return john, nil
}

func QueryCars(ctx context.Context, user *ent.User) error {
	cars, err := user.QueryCars().All(ctx)
	if err != nil {
		return fmt.Errorf("failed querying user cars: %w", err)
	}
	log.Println("returned cars:", cars)

	// What about filtering specific cars.
	ford, err := user.QueryCars().
		Where(car.Model("Ford")).
		Only(ctx)
	if err != nil {
		return fmt.Errorf("failed querying user cars: %w", err)
	}
	log.Println(ford)
	return nil
}

func QueryAllCars(ctx context.Context, client *ent.Client) error {
	cars, err := client.Car.Query().All(ctx)
	if err != nil {
		return fmt.Errorf("failed querying cars: %w", err)
	}
	log.Println("all returned cars:", cars)
	return nil
}

func QueryCarUsers(ctx context.Context, user *ent.User) error {
	cars, err := user.QueryCars().All(ctx)
	if err != nil {
		return fmt.Errorf("failed querying user cars: %w", err)
	}
	// Query the inverse edge.
	for _, c := range cars {
		owner, err := c.QueryOwner().Only(ctx)
		if err != nil {
			return fmt.Errorf("failed querying car %q owner: %w", c.Model, err)
		}
		log.Printf("car %q owner: %q\n", c.Model, owner.Name)
	}
	return nil
}

func CreateGraph(ctx context.Context, client *ent.Client) error {
	// ----- //
	// Users //
	// ----- //

	thomas, err := client.User.
		Create().
		SetAge(30).
		SetName("Thomas").
		Save(ctx)
	if err != nil {
		return err
	}
	anna, err := client.User.
		Create().
		SetAge(28).
		SetName("Anna").
		Save(ctx)
	if err != nil {
		return err
	}

	// ---- //
	// Cars //
	// ---- //

	err = client.Car.
		Create().
		SetModel("Tesla").
		SetRegisteredAt(time.Now()).
		SetOwner(thomas).
		Exec(ctx)
	if err != nil {
		return err
	}
	err = client.Car.
		Create().
		SetModel("Mazda").
		SetRegisteredAt(time.Now()).
		SetOwner(thomas).
		Exec(ctx)
	if err != nil {
		return err
	}
	err = client.Car.
		Create().
		SetModel("Ford").
		SetRegisteredAt(time.Now()).
		SetOwner(anna).
		Exec(ctx)
	if err != nil {
		return err
	}

	// ------ //
	// Groups //
	// ------ //

	err = client.Group.
		Create().
		SetName("GitLab").
		AddUsers(anna, thomas).
		Exec(ctx)
	if err != nil {
		return err
	}
	err = client.Group.
		Create().
		SetName("GitHub").
		AddUsers(thomas).
		Exec(ctx)
	if err != nil {
		return err
	}
	log.Println("The graph was created successfully")
	return nil
}

func QueryGithub(ctx context.Context, client *ent.Client) error {
	cars, err := client.Group.
		Query().
		Where(group.Name("GitHub")).
		QueryUsers().
		QueryCars().
		All(ctx)
	if err != nil {
		return fmt.Errorf("failed getting cars: %w", err)
	}
	log.Println("cars returned:", cars)
	return nil
}

func QueryArielCars(ctx context.Context, client *ent.Client) error {
	thomas := client.User.
		Query().
		Where(
			user.HasCars(),
			user.Name("Thomas"),
		).
		OnlyX(ctx)
	cars, err := thomas.
		QueryGroups().
		QueryUsers().
		QueryCars().
		Where(
			car.Not(
				car.Model("Mazda"),
			),
		).
		All(ctx)
	if err != nil {
		return fmt.Errorf("failed getting cars: %w", err)
	}
	log.Println("cars returned:", cars)
	return nil
}

func QueryGroupWithUsers(ctx context.Context, client *ent.Client) error {
	groups, err := client.Group.
		Query().
		Where(group.HasUsers()).
		All(ctx)
	if err != nil {
		return fmt.Errorf("failed getting groups: %w", err)
	}
	log.Println("groups returned:", groups)
	return nil
}

func main() {
	// in-memory sqlite db
	// client, err := ent.Open("sqlite3", "file:ent?mode=memory&cache=shared&_fk=1")

	client, err := ent.Open("sqlite3", "file:ent.db?_fk=1")
	if err != nil {
		log.Fatalf("failed opening connection to sqlite: %v", err)
	}
	defer func() { _ = client.Close() }()

	ctx := context.Background()

	// Run the auto migration tool.
	if err := client.Schema.Create(ctx); err != nil {
		log.Fatalf("failed creating schema resources: %v", err)
	}

	if _, err = CreateUser(ctx, client); err != nil {
		log.Fatal(err)
	}

	if _, err = QueryUser(ctx, client); err != nil {
		log.Fatal(err)
	}

	ariel, err := CreateCars(ctx, client)
	if err != nil {
		log.Fatal(err)
	}

	if err := QueryCars(ctx, ariel); err != nil {
		log.Fatal(err)
	}

	if err := QueryCarUsers(ctx, ariel); err != nil {
		log.Fatal(err)
	}

	if err := CreateGraph(ctx, client); err != nil {
		log.Fatal(err)
	}

	if err := QueryGithub(ctx, client); err != nil {
		log.Fatal(err)
	}

	if err := QueryArielCars(ctx, client); err != nil {
		log.Fatal(err)
	}

	if err := QueryGroupWithUsers(ctx, client); err != nil {
		log.Fatal(err)
	}
	if err := QueryAllCars(ctx, client); err != nil {
		log.Fatal(err)
	}
}
