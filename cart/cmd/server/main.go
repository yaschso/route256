package main

import (
	"os"
	app2 "route256/cart/internal/app"
)

func main() {
	app, err := app2.NewApp(os.Getenv("CONFIG_FILE"))
	if err != nil {
		panic(err)
	}

	if err := app.ListenAndServe(); err != nil {
		panic(err)
	}
}
