package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"
)

const (
	HORIZONTAL      = "horizontal"
	VERTICAL        = "vertical"
	CLEAR_SCREEN    = "\033[2J"
	HIDE_CURSOR     = "\033[?25l"
	CURSOR_TOP_LEFT = "\033[H"
	SIM_DELAY       = 20 // time in ms between iterations
)

var inputDir string
var iterationBreakpoints = []int{0, 1, 10, 100, 1000}

func main() {

	// The program expects a directory as the first argument.
	// It will look for 'starting_position.png', 'horizontal_tunnel.png', and 'vertical_tunnel.png' in this directory.
	if len(os.Args) < 2 {
		fmt.Println("Please provide an input directory containing 'starting_position.png', 'horizontal_tunnel.png', and 'vertical_tunnel.png' as the first argument")
		os.Exit(1)
	}

	inputDir = os.Args[1] + string(os.PathSeparator)

	// Load initial state from PNG
	grid, err := loadInitialState(inputDir + "starting_position.png")
	if err != nil {
		fmt.Printf("Error loading PNG: %v\n", err)
		os.Exit(1)
	}

	// Load and apply wormholes
	wormholes, err := loadWormholes(inputDir + "horizontal_tunnel.png")
	if err != nil {
		fmt.Printf("Error loading horizontal wormholes: %v\n", err)
		os.Exit(1)
	}
	grid.ApplyWormholes(wormholes, HORIZONTAL)

	wormholes, err = loadWormholes(inputDir + "vertical_tunnel.png")
	if err != nil {
		fmt.Printf("Error loading vertical wormholes: %v\n", err)
		os.Exit(1)
	}
	grid.ApplyWormholes(wormholes, VERTICAL)

	run(grid)
}

func run(grid *Grid) {
	fmt.Print(CLEAR_SCREEN, HIDE_CURSOR)

	// Run simulation
	iteration := 0
	for {
		fmt.Print(CURSOR_TOP_LEFT)

		// Display current generation
		fmt.Print(grid.String())
		fmt.Printf("Iteration %d", iteration)

		// Check for stopping points
		if len(iterationBreakpoints) > 0 && iteration == iterationBreakpoints[0] {
			iterationBreakpoints = iterationBreakpoints[1:]

			fmt.Print("\nBreakpoint. Type 'save' to save the current state. Press Enter to continue...\n")
			input, _ := bufio.NewReader(os.Stdin).ReadString('\n')
			input = strings.TrimSpace(input)

			// Save state if the user typed 'save'
			if input == "save" {
				err := saveGridAsPNG(grid, fmt.Sprintf(inputDir+"%d.png", iteration))
				if err != nil {
					fmt.Printf("Error saving PNG: %v\n", err)
				}
			}

			fmt.Print(CLEAR_SCREEN)
		}

		grid.Iterate()
		iteration++

		// Small delay for visibility
		time.Sleep(SIM_DELAY * time.Millisecond)
	}
}
