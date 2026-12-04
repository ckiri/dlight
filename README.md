# Daylight

A wrapper and daemon for Linux. It displays day and night states, sunrise and
sunset times or runs commands at dawn and dusk.

---

## Intro

Daylight calculates the sunrise and sunset times of a given location. It
consists of two parts: The wrapper `daylight` which outputs data to
stdout and the daemon `daylightd` which runs commands at sunrise and sunset.

My usecase for daylight is to change system colorschemes on sunrise (from
dark to light) and on sunset (from light to dark). I bet there are plenty of
other scenarios, but changing my systems scheme was the main motivation.

## Usage

### Daemon

Daemon usage (pretty useful if you're a vampire):

    daylightd \
        -location 52.52:13.405 \
        -sunrise-command "notify-send 'Sunrise: Hide in the dark!'" \
        -sunset-command "notify-send 'Sunset: Time to hunt!'"

The matching command runs once a sunrise (`-sunrise-command`) or sunset
(`-sunset-command`) occures. It is also possible to run a matching command at
start by using the `-at-start` flag. The daemon sleeps until the next
transition and re-evaluates at least every 15 minutes so that suspend/resume,
clock drift and day rollovers cannot leave a stale state behind. It is also
possible to add positive and negative time offsets to the calculated transition
times by using `-sunrise-offset` (sunrise) and `-sunset-offset` (sunset).
`-sunrise-offset=30m` offsets the `-sunrise-command` by 30 minutes after the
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
`internal/sun` module. This module uses low precision NOAA/Greadl-formular for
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

Show the current state only:

    $ daylight -location 52.52:13.405 -state
    night

Show the sunrise time only:

    $ daylight -location 52.52:13.405 -sunrise
    07:59


Which is useful for quick and dirty scripting.

There is also the possibility to optain data from a different location. To do
this, specify the location (`-location`) and the time zone (`-time-zone`).
Here are a few examples:

Anchorage, Alaska:

    $ daylight -location 61.3:-149.3 -time-zone US/Alaska 
    sunrise:  09:49
    sunset:   15:46
    state:    day

Tokyo, Japan:

    $ daylight -location 35.6:139.7 -time-zone Asia/Tokyo
    sunrise:  06:35
    sunset:   16:28
    state:    day

Melbournde, Australia:

    $ daylight -location -35.51:144.84 -time-zone Australia/Melbourne 
    sunrise:  05:58
    sunset:   20:23
    state:    day

Accra, Ghana:

    $ daylight -location 0.0:0.0 -time-zone Africa/Accra            
    sunrise:  05:47
    sunset:   17:54
    state:    day

Edge-cases are locations near the north and south pole with polar days/nights:

South pole:

    $ daylight -location -90:-180 -time-zone Antarctica/South_Pole -verbose
    2026/12/04 00:05:17 polar condition: day, no transition today
    sunrise:  11:39
    sunset:   11:39
    state:    day
    
Lonyearbyen, Norway (Spitzbergen):

    $ daylight -location 78.30:-16.10 -time-zone Arctic/Longyearbyen -verbose
    2026/12/04 00:10:51 polar condition: night, no transition today
    sunrise:  00:53
    sunset:   00:53
    state:    night

**Note**: Running Daylight without a specified time zone falls back to the
systems current time zone.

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
programm with the `-h`-flag. There are also man pages for both daylight (`man
daylight`) and daylightd (`man daylightd`).
