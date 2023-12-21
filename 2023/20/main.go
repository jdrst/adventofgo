package main

import (
	"fmt"
	"strings"

	"github.com/jdrst/adventofgo/util"
)

func main() {
	fmt.Printf("First part: %v\n", partOne(util.ReadFile("input.txt")))
	fmt.Printf("Second part: %v\n", partTwo(util.ReadFile("input.txt")))
}

func partOne(file util.File) int {
	lines := file.AsLines()
	modules := make(map[string]Module, len(lines)-1)
	broadcast := make([]Signal, 0)
	for _, l := range lines {
		if strings.HasPrefix(string(l), "broadcaster") {
			s := strings.Split(string(l), " -> ")
			initial := strings.Split(s[1], ", ")
			broadcast = make([]Signal, len(initial))
			for i, n := range initial {
				broadcast[i] = Signal{
					from:  "broadcaster",
					to:    n,
					pulse: Low,
				}
			}
			continue
		}

		name, mod := parseModule(string(l))
		modules[name] = mod
	}

	for name, module := range modules {
		for _, d := range module.Destinations() {
			if destModule, ok := modules[d]; ok {
				if con, ok := destModule.(*Conjunction); ok {
					con.AddInput(name)
				}
			}
		}
	}

	lows, highs := 0, 0
	presses := 0
	for presses < 1000 {
		signals := broadcast
		presses++
		lows++

		for hasSignal(signals) {
			// fmt.Println(signals)
			nextSignals := make([]Signal, 0)
			for _, s := range signals {
				switch s.pulse {
				case Low:
					lows++
				case High:
					highs++
				}

				if module, ok := modules[s.to]; ok {
					newPulse := module.Receive(s.pulse, s.from)
					if newPulse != None {
						for _, d := range module.Destinations() {
							nextSignals = append(nextSignals, Signal{
								from:  s.to,
								to:    d,
								pulse: newPulse,
							})
						}
					}
				}
			}
			signals = nextSignals
		}
	}

	return lows * highs
}

func partTwo(file util.File) int {
	lines := file.AsLines()
	modules := make(map[string]Module, len(lines)-1)
	broadcast := make([]Signal, 0)
	for _, l := range lines {
		if strings.HasPrefix(string(l), "broadcaster") {
			s := strings.Split(string(l), " -> ")
			initial := strings.Split(s[1], ", ")
			broadcast = make([]Signal, len(initial))
			for i, n := range initial {
				broadcast[i] = Signal{
					from:  "broadcaster",
					to:    n,
					pulse: Low,
				}
			}
			continue
		}

		name, mod := parseModule(string(l))
		modules[name] = mod
	}

	var conjunctionToCheck string
	for name, module := range modules {
		for _, d := range module.Destinations() {
			if d == "rx" {
				conjunctionToCheck = name
			}

			if destModule, ok := modules[d]; ok {
				if con, ok := destModule.(*Conjunction); ok {
					con.AddInput(name)
				}
			}
		}
	}

	minPressesForHigh := make(map[string]int)
	ctc, _ := modules[conjunctionToCheck].(*Conjunction)
	fromModuleNr := len(ctc.inputs)

	presses := 0
	for {
		signals := broadcast
		presses++

		for hasSignal(signals) {
			nextSignals := make([]Signal, 0)
			for _, s := range signals {
				if s.to == conjunctionToCheck && s.pulse == High {
					if _, ok := minPressesForHigh[s.from]; !ok {
						minPressesForHigh[s.from] = presses
					}
				}
				if len(minPressesForHigh) == fromModuleNr {
					res := 1
					for _, num := range minPressesForHigh {
						res = lcm(res, num)
					}
					return res
				}

				if module, ok := modules[s.to]; ok {
					newPulse := module.Receive(s.pulse, s.from)
					if newPulse != None {
						for _, d := range module.Destinations() {
							nextSignals = append(nextSignals, Signal{
								from:  s.to,
								to:    d,
								pulse: newPulse,
							})
						}
					}
				}
			}
			signals = nextSignals
		}

	}
}

type Pulse int

const (
	None Pulse = iota
	Low
	High
)

type Module interface {
	Receive(Pulse, string) Pulse
	Destinations() []string
}

type FlipFlop struct {
	on           bool
	destinations []string
}

type Conjunction struct {
	inputs       map[string]Pulse
	destinations []string
}

func (c *Conjunction) Receive(p Pulse, from string) Pulse {
	if _, ok := c.inputs[from]; !ok {
		panic("unknown input")
	}
	c.inputs[from] = p
	for _, i := range c.inputs {
		if i == Low {
			return High
		}
	}
	return Low
}

func (c *Conjunction) Destinations() []string {
	return c.destinations
}

func (c *Conjunction) AddInput(name string) {
	c.inputs[name] = Low
}

type Signal struct {
	from  string
	to    string
	pulse Pulse
}

func (f *FlipFlop) Receive(p Pulse, from string) Pulse {
	if p == High {
		return None
	}
	if f.on {
		f.on = false
		return Low
	}
	f.on = true
	return High
}

func (f *FlipFlop) Destinations() []string {
	return f.destinations
}

func hasSignal(signals []Signal) bool {
	for _, s := range signals {
		if s.pulse != None {
			return true
		}
	}
	return false
}

func parseModule(ms string) (string, Module) {
	s := strings.Split(ms, " -> ")
	destinations := strings.Split(s[1], ", ")
	switch s[0][0] {
	case '%':
		return s[0][1:], &FlipFlop{
			on:           false,
			destinations: destinations,
		}
	case '&':
		return s[0][1:], &Conjunction{
			inputs:       map[string]Pulse{},
			destinations: destinations,
		}
	}
	panic("unknown module")
}

func (s Signal) String() string {
	return fmt.Sprintf("%v -%v -> %v", s.from, s.pulse, s.to)
}

func (p Pulse) String() string {
	switch p {
	case Low:
		return "low"
	case High:
		return "high"
	case None:
		return "none"
	}
	panic("unhandled pulse case in String()")
}

func lcm(a, b int) int {
	return (a * b / gcd(a, b))
}

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}
