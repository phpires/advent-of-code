package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func main() {
	fmt.Println("The dial starts pointing at 50.")

	const MaxPointer = 100
	const MinPointer = 0
	const PointerPassword = 0

	dialPointer := 50
	password := 0

	f, err := os.Open("input-day01-01.txt")
	if err != nil {
		fmt.Printf("Error opening file: %v\n", err)
		return
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		operation, step := getCoordinates(line)
		fmt.Printf("The dial is rotated %v%v\n", operation, step)
		if step > MaxPointer {
			step = (step % MaxPointer)
		}
		switch operation {
		case "L":
			dialPointer -= step
			if dialPointer < MinPointer {
				dialPointer = MaxPointer + dialPointer
				fmt.Printf("Pointer negative. Fixing it to the correct position\n")
			}
			if dialPointer < MinPointer {
				dialPointer = MaxPointer + dialPointer
				fmt.Printf("Pointer still negativeat value: %v. Exiting program.\n", dialPointer)
				os.Exit(1)
			}
		case "R":
			dialPointer += step
			if dialPointer >= MaxPointer {
				dialPointer = dialPointer - MaxPointer
				fmt.Printf("Pointer above max. Fixing it to the correct position\n")
			}
			if dialPointer >= MaxPointer {
				dialPointer = dialPointer - MaxPointer
				fmt.Printf("Pointer still above max at value: %v. Exiting program.\n", dialPointer)
				os.Exit(1)
			}

		}
		if dialPointer == 0 {
			password += 1
		}
		fmt.Printf("The dial is pointing at %v\n", dialPointer)
	}
	fmt.Printf("The password is: %d\n", password)

}

func getCoordinates(line string) (string, int) {
	n, err := strconv.Atoi(line[1:])
	if err != nil {
		fmt.Printf("Error converting number from input: %v\n", err)
	}
	return line[0:1], n
}
