package cli

import (
	"os"

	"github.com/dubeyKartikay/lazyspotify/core/doctor"
)

func doctorHandler(args []string) {
	noNetwork := false
	for _, a := range args[1:] {
		if a != "--no-network" {
			printUsage()
			return
		}
		noNetwork = true
	}
	os.Exit(doctor.Run(os.Stdout, doctor.RealEnv(), noNetwork))
}
