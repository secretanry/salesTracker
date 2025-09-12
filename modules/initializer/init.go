package initializer

import (
	"context"
	"log"

	"base/modules/config"
	"base/modules/graceful"
	"base/modules/monitoring"
	"base/modules/pg"
	"base/modules/server"
)

var (
	initializedUnitsList []Initializable
)

func Init() {
	var err error
	err = graceful.Init()
	if err != nil {
		log.Fatal(err)
	}

	unitsList := []Initializable{
		new(config.Config),
		new(monitoring.Monitoring),
		new(pg.Postgres), // Initialize Postgres before server to ensure DB is available
	}
	initUnits(unitsList)


	serverUnit := new(server.Server)
	if err := serverUnit.Init(make(chan error)); err != nil {
		log.Printf("Failed to initialize server: %v", err)
		graceful.DoShutdown()
	} else {
		initializedUnitsList = append(initializedUnitsList, serverUnit)
		log.Println(serverUnit.SuccessfulMessage())
	}

	optionalUnits, err := identifyOptionalUnits()
	if err != nil {
		log.Println(err)
		graceful.DoShutdown()
	}
	initUnits(optionalUnits)

	setupHealthCheckers()
}

func Shutdown(ctx context.Context) {
	for _, u := range initializedUnitsList {
		err := u.Shutdown(ctx)
		if err != nil {
			log.Println(err)
		}
	}
}

func handleErrors(errChan chan error) {
	for {
		select {
		case <-graceful.GetContext().Done():
			return
		case err := <-errChan:
			log.Printf("asyncronous task error: %v", err)
			graceful.DoShutdown()
			return
		}
	}
}

func identifyOptionalUnits() ([]Initializable, error) {
	units := make([]Initializable, 0)
	return units, nil
}

func initUnits(units []Initializable) {
	errChan := make(chan error)
	go handleErrors(errChan)
	for i := range units {
		u := units[i]
		select {
		case <-graceful.GetContext().Done():
			return
		default:
			err := u.Init(errChan)
			if err != nil {
				log.Println(err)
				graceful.DoShutdown()
			} else {
				initializedUnitsList = append(initializedUnitsList, u)
				log.Println(u.SuccessfulMessage())
			}
		}
	}
	return
}

type Initializable interface {
	Init(chan error) error
	SuccessfulMessage() string
	Shutdown(ctx context.Context) error
}

func setupHealthCheckers() {
	mon := monitoring.GetMonitoring()
	if mon == nil {
		log.Println("Warning: Monitoring not initialized, skipping health checker setup")
		return
	}

	for _, unit := range initializedUnitsList {
		if postgres, ok := unit.(*pg.Postgres); ok {
			mon.GetHealthChecker().SetDatabase(postgres)
			log.Println("Database health checker configured")
			break
		}
	}
}
