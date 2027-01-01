package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func usage() {
	fmt.Println("tetr-sensor -- TetR-GFP phone sensor simulator")
	fmt.Println()
	fmt.Println("usage:")
	fmt.Println("  tetr-sensor [--matrix buffer|1:10|1:4|whole] [--hours N] [--max UG_L]")
	fmt.Println("              [--points N] [--replicates N] [--seed N] [--csv]")
	fmt.Println()
	fmt.Println("examples:")
	fmt.Println("  tetr-sensor")
	fmt.Println("  tetr-sensor --matrix 1:10 --hours 4 --replicates 20")
	fmt.Println("  tetr-sensor --csv --matrix 1:10 --max 1000 > curve.csv")
}

func main() {
	args := os.Args[1:]
	if len(args) > 0 && (args[0] == "help" || args[0] == "-h" || args[0] == "--help") {
		usage()
		return
	}
	if err := cmdSensor(args); err != nil {
		fmt.Fprintln(os.Stderr, "tetr-sensor: "+err.Error())
		os.Exit(1)
	}
}

func clampFloat(x, lo, hi float64) float64 {
	if x < lo {
		return lo
	}
	if x > hi {
		return hi
	}
	return x
}

func splitArgs(args []string, valueFlags map[string]bool) (positional []string, flags map[string]string, err error) {
	flags = map[string]string{}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			positional = append(positional, args[i+1:]...)
			break
		}
		if strings.HasPrefix(a, "-") && a != "-" {
			name := strings.TrimLeft(a, "-")
			if eq := strings.Index(name, "="); eq >= 0 {
				flags[name[:eq]] = name[eq+1:]
				continue
			}
			if valueFlags[name] {
				if i+1 >= len(args) {
					return nil, nil, fmt.Errorf("flag -%s needs a value", name)
				}
				flags[name] = args[i+1]
				i++
			} else {
				flags[name] = "true"
			}
			continue
		}
		positional = append(positional, a)
	}
	return positional, flags, nil
}

func intFlag(flags map[string]string, name string, def int) (int, error) {
	s, ok := flags[name]
	if !ok {
		return def, nil
	}
	n, err := strconv.Atoi(s)
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("flag -%s expects a positive integer, got %q", name, s)
	}
	return n, nil
}

func floatFlag(flags map[string]string, name string, def float64) (float64, error) {
	s, ok := flags[name]
	if !ok {
		return def, nil
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, fmt.Errorf("flag -%s expects a number, got %q", name, s)
	}
	return v, nil
}

func hasFlag(flags map[string]string, name string) bool {
	v, ok := flags[name]
	return ok && v != "false" && v != "0"
}
