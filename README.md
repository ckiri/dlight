# Daylight

Daylight calculates the sunrise and sunset times of a given location. It
consists of two parts: The wrapper daylight which outputs data to
stdout and the daemon daylightd which runs commands at sunrise and sunset.

## Usage

### Daemon

Daemon usage (pretty useful if you're a vampire):

    daylightd \
        -location 52.52:13.405 \
        -sunrise-command "notify-send 'Sunrise: Hide in the dark!'" \
        -sunset-command "notify-send 'Sunset: Time to hunt!'"

The matching command runs once a sunrise `-sunrise-command` or sunset
`-sunset-command` occures. It is also possible to run a matching command at
start by using the `-at-start` flag. The daemon sleeps until the next
transition and re-evaluates at least every 15 minutes so that suspend/resume,
clock drift and day rollovers cannot leave a stale state behind. It is also
possible to add positive and negative time offsets to the calculated transition
times. Using `-sunrise-offset=30m` offsets the `-sunrise-command` by 30 minutes after the
calculated sunrise, while `-sunset-offset=-30m` executes the `-sunset-command`
30 minutes before the calculated sunset.

Here is a concrete example of commands, offsets and matching command execution
at start:

    daylightd \
        -location 52.52:13.405 \
        -sunrise-command 'switch_scheme.sh --light' \
        -sunrise-offset=30m \
        -sunset-command 'switch_scheme.sh --dark' \
        -sunset-offset=-30m \
        -at-start

### Wrapper

Wrapper usage:

    daylight -location 52.52:13.405

The wrapper on the other hand does not execute commands. It soley outputs the
calculated data. It is called wrapper because it exposes the results of the
`internal/sun` module. This module uses low precision NOAA/GRAD-formular for
calculation, which is good for about a minute of precision resulution. Running
the wrapper with just the location coordinates gives you a human readable
output:

    sunrise:  07:58
    sunset:   16:28
    state:    night

It also allows for structured JSON output by using the `-json` flag. This is
convenient if you need easy, machine parsable output (e.g. for usage with
programms like jq):
      
    {
      "sunrise_time": "2026-12-03T07:58:56.238885834+01:00",
      "sunset_time": "2026-12-03T16:28:07.78000484+01:00",
      "current_state": "night"
    }

The wrapper also allows to display single values only by specifying them as a flag.
Which is useful for quick and dirty scripting.

## Build

Prerequisites: 
- Go `>=1.27.4`
- Make

Build the wrapper and daemon by running:

    git clone https://git.ckiri.com/cmk/daylight.git
    cd daylight
    make install

## Help

All options for both the wrapper and daemon can be optained by running each
programm with the `-h`-flag. There are also man pages for both daylight
daylight and daylightd.
