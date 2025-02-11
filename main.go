package main


func main() {

    log := setupLogging(2)

    log.Debug().Msg("This is a debug message")
    log.Info().Msg("This is an info message")
    log.Warn().Msg("This is a warning message")
    log.Error().Msg("This is an error message")
}
