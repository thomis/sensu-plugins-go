package main

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/thomis/sensu-plugins-go/pkg/check"
)

const (
	leapNotSynchronised = "Not synchronised"
	trackingFields      = 14
)

// commandTimeout is how long chronyc may take to answer
var commandTimeout = 10 * time.Second

// options are the thresholds of the check
type options struct {
	path       string
	warn       int     // age of the last update in seconds
	crit       int     // age of the last update in seconds
	offsetWarn float64 // offset of the system clock in milliseconds, 0 = off
	offsetCrit float64 // offset of the system clock in milliseconds, 0 = off
}

// tracking is what "chronyc -c tracking" reports, as far as the check needs it
type tracking struct {
	referenceID string
	reference   string
	stratum     int
	refTime     time.Time
	offset      float64 // seconds, system clock against NTP time
	leapStatus  string
}

func main() {
	c := check.New("CheckChrony")
	execute(c, runChronyc, time.Now())
}

// execute reads the options, asks chrony and reports the result
func execute(c *check.CheckStruct, runner func(path string) (string, error), now time.Time) {
	var o options

	c.Option.StringVarP(&o.path, "path", "p", "/usr/bin/chronyc", "Path of chronyc")
	c.Option.IntVarP(&o.warn, "warn", "w", 3600, "Warning if the last update is older (seconds)")
	c.Option.IntVarP(&o.crit, "crit", "c", 7200, "Critical if the last update is older (seconds)")
	c.Option.Float64VarP(&o.offsetWarn, "offset-warn", "o", 0, "Warning if the clock is further off (milliseconds, 0 = off)")
	c.Option.Float64VarP(&o.offsetCrit, "offset-crit", "O", 0, "Critical if the clock is further off (milliseconds, 0 = off)")
	c.Init()

	if err := o.validate(); err != nil {
		c.Error(err)
		return
	}

	output, err := runner(o.path)
	if err != nil {
		c.Error(err)
		return
	}

	t, err := parseTracking(output)
	if err != nil {
		c.Error(err)
		return
	}

	level, message := evaluate(t, now, o)
	report(c, level, message)
}

// validate refuses thresholds that make no sense
func (o options) validate() error {
	if o.warn < 0 || o.crit < 0 || o.offsetWarn < 0 || o.offsetCrit < 0 {
		return errors.New("thresholds must not be negative")
	}
	if o.warn > o.crit {
		return fmt.Errorf("warn (%d) must not be greater than crit (%d)", o.warn, o.crit)
	}
	if o.offsetWarn > 0 && o.offsetCrit > 0 && o.offsetWarn > o.offsetCrit {
		return fmt.Errorf("offset-warn (%g) must not be greater than offset-crit (%g)", o.offsetWarn, o.offsetCrit)
	}
	return nil
}

// runChronyc returns the output of "chronyc -c tracking"
func runChronyc(path string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), commandTimeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, path, "-c", "tracking")
	cmd.WaitDelay = time.Second

	out, err := cmd.CombinedOutput()
	if ctx.Err() == context.DeadlineExceeded {
		return "", fmt.Errorf("no answer from [%s] within %s", path, commandTimeout)
	}
	if err != nil {
		detail := strings.TrimSpace(string(out))
		if detail == "" {
			return "", fmt.Errorf("unable to run [%s]: %w", path, err)
		}
		return "", fmt.Errorf("unable to run [%s]: %w (%s)", path, err, detail)
	}

	return string(out), nil
}

// parseTracking reads one line of "chronyc -c tracking":
// ref id, reference, stratum, ref time, system time, last offset, rms offset, frequency,
// residual frequency, skew, root delay, root dispersion, update interval, leap status
func parseTracking(output string) (tracking, error) {
	var t tracking

	line := strings.TrimSpace(output)
	if line == "" {
		return t, errors.New("chronyc returned nothing")
	}
	if strings.Contains(line, "\n") {
		lines := strings.Split(line, "\n")
		line = strings.TrimSpace(lines[len(lines)-1])
	}

	fields := strings.Split(line, ",")
	if len(fields) != trackingFields {
		return t, fmt.Errorf("unexpected output of chronyc [%s]", line)
	}

	stratum, err := strconv.Atoi(fields[2])
	if err != nil {
		return t, fmt.Errorf("unexpected stratum [%s]", fields[2])
	}

	refTime, err := strconv.ParseFloat(fields[3], 64)
	if err != nil {
		return t, fmt.Errorf("unexpected reference time [%s]", fields[3])
	}

	offset, err := strconv.ParseFloat(fields[4], 64)
	if err != nil {
		return t, fmt.Errorf("unexpected system time [%s]", fields[4])
	}

	seconds, fraction := math.Modf(refTime)

	t.referenceID = fields[0]
	t.reference = fields[1]
	t.stratum = stratum
	t.refTime = time.Unix(int64(seconds), int64(fraction*1e9)).UTC()
	t.offset = offset
	t.leapStatus = fields[13]

	return t, nil
}

// evaluate turns what chrony reports into a level (ok|warning|critical) and a message
func evaluate(t tracking, now time.Time, o options) (string, string) {
	if t.leapStatus == leapNotSynchronised || t.stratum == 0 || t.refTime.Unix() <= 0 {
		return "critical", "Clock is not synchronised"
	}

	age := int(now.Sub(t.refTime).Seconds())
	if age < 0 {
		age = 0
	}
	offset := math.Abs(t.offset) * 1000

	message := fmt.Sprintf("Synchronised to %s (stratum %d), last update %s ago, offset %.3f ms",
		t.name(), t.stratum, formatAge(age), offset)

	switch {
	case age > o.crit:
		return "critical", fmt.Sprintf("%s, last update is older than %s", message, formatAge(o.crit))
	case o.offsetCrit > 0 && offset > o.offsetCrit:
		return "critical", fmt.Sprintf("%s, offset is more than %g ms", message, o.offsetCrit)
	case age > o.warn:
		return "warning", fmt.Sprintf("%s, last update is older than %s", message, formatAge(o.warn))
	case o.offsetWarn > 0 && offset > o.offsetWarn:
		return "warning", fmt.Sprintf("%s, offset is more than %g ms", message, o.offsetWarn)
	}

	return "ok", message
}

// name is the reference as chrony reports it, the reference id if there is no name or address
func (t tracking) name() string {
	if t.reference != "" {
		return t.reference
	}
	return t.referenceID
}

// formatAge renders seconds as "5 s", "3 min 20 s" or "2 h 5 min"
func formatAge(seconds int) string {
	switch {
	case seconds < 60:
		return fmt.Sprintf("%d s", seconds)
	case seconds < 3600:
		if seconds%60 == 0 {
			return fmt.Sprintf("%d min", seconds/60)
		}
		return fmt.Sprintf("%d min %d s", seconds/60, seconds%60)
	default:
		if (seconds%3600)/60 == 0 {
			return fmt.Sprintf("%d h", seconds/3600)
		}
		return fmt.Sprintf("%d h %d min", seconds/3600, (seconds%3600)/60)
	}
}

// report maps a level (ok|warning|critical) to the matching check result
func report(c *check.CheckStruct, level string, message string) {
	switch level {
	case "critical":
		c.Critical(message)
	case "warning":
		c.Warning(message)
	default:
		c.Ok(message)
	}
}
