package main

import (
   "github.com/rs/zerolog"
   "github.com/rs/zerolog/log"
   "os"
   "time"
)


func setupLogging(verbosity int) zerolog.Logger {

    // Set the default output to console
    logger := log.Output(zerolog.ConsoleWriter{Out: os.Stderr, TimeFormat: time.RFC3339})

    // Set log level based on verbosity
    switch verbosity {
    case 0:
        zerolog.SetGlobalLevel(zerolog.WarnLevel)
    case 1:
        zerolog.SetGlobalLevel(zerolog.InfoLevel)
    case 2:
        zerolog.SetGlobalLevel(zerolog.DebugLevel)
    case 3:
        zerolog.SetGlobalLevel(zerolog.TraceLevel)
    default:
        zerolog.SetGlobalLevel(zerolog.WarnLevel) 
    }

    return logger

}
