package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
)

func main() {
	reader := bufio.NewScanner(os.Stdin)
	var k []float64
	for reader.Scan() {
		t := reader.Text()
		n, err := strconv.Atoi(t)
		if err != nil {
			fmt.Print(err)
			return
		}
		if len(k) > 2 && (n > int(Average(k))*2 || n < int(Average(k)*0.3)) {
			n = int(Average(k))
		}
		k = append(k, float64(n))
		Answer(k)
	}
}

func Average(num []float64) float64 {
	// var sum float64
	// for _, number := range num {
	// 	sum += number
	// }
	// sampleCount := float64(len(num))
	// Aver := sum / sampleCount
	// return math.Round(Aver)

	var sum float64
	for _, val := range num {
		sum += val
	}
	average := int(math.Round(sum / float64(len(num))))
	return float64(average)
}

func Variance(num []float64, avg float64) float64 {
	// var sum float64
	// for _, i := range num {
	// 	sum += math.Pow(i-avg, 2)
	// }
	// sd := sum / float64(len(num))
	// return sd

	var varianceSum float64
	for _, val := range num {
		varianceSum += math.Pow(val-float64(avg), 2)
	}
	variance := int(math.Round(varianceSum / float64(len(num))))
	return float64(variance)
}

func Std(n []float64, avg float64) float64 {
	// return math.Sqrt(float64(Variance(n, avg)))
	std := int(math.Round(math.Sqrt(float64(Variance(n, avg)))))
	return float64(std)
}

func Answer(num []float64) {
	avg := Average(num)
	div := Std(num, avg)
	upper := avg + div*1.28
	lower := avg - div*1.28
	fmt.Println(lower, upper)
}