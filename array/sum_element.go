package main

import "fmt"

func arraySum(nums []int) int {
	sum := 0

	for i := 0; i < len(nums); i++ {
		sum += nums[i]
	}

	return sum
}

func main() {
	nums := []int{1, 2, 3, 4, 5}

	fmt.Println(arraySum(nums))
}
