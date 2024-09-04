package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
)

func main() {
	var nums []int
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		input := scanner.Text()
		val, err := strconv.Atoi(input)
		if err != nil {
			fmt.Println("ERROR:", err)
			return
		}
		if val > 200 || val < 100 {
			val = 150
		}
		nums = append(nums, val)
		avr := Average(nums)
		standard := StandardDeviation(nums)
		lowbound := int(math.Round(avr - standard))
		upbound := int(math.Round(avr + standard))

		fmt.Printf("%v %v\n", lowbound, upbound)
	}
}

func Average(arr []int) float64 {
	if len(arr) == 0 {
		return 0 // Avoid division by zero if slice is empty
	}
	var sum int
	for _, value := range arr {
		sum += value
	}
	avg := float64(sum) / float64(len(arr))
	return avg
}

func StandardDeviation(arr []int) float64 {
	if len(arr) <= 1 {
		return 0 // Handle the case for insufficient data
	}
	avg := Average(arr) // Assuming Average returns float64
	sum := 0.0
	for _, value := range arr {
		diff := float64(value) - float64(avg)
		sum += diff * diff
	}
	variance := sum / float64(len(arr))
	// Return the rounded variance as an integer
	return math.Round(math.Sqrt(float64(variance)))

}
