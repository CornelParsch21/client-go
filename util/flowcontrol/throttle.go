// Added sanity check for burst
// If burst is less than 1, set to 1 and log warning
func NewLimiter(r rate.Limit, b int) *rate.Limiter {
    if b < 1 {
        log.Warnf("burst %d is less than 1, resetting to 1", b)
        b = 1
    }
    return rate.NewLimiter(r, b)
}
