package main

import (
	"context"
	"time"

	"base/modules/graceful"
	"base/modules/initializer"
)

func main() {
	initializer.Init()
	<-graceful.GetContext().Done()
	ctx, cancel := context.WithTimeout(graceful.GetContext(), time.Second*5)
	defer cancel()
	initializer.Shutdown(ctx)
}
