package main

import "fmt"

func largest(nums []int) int {
	large := nums[0]

	for i := 0; i < len(nums); i++ {
		if nums[i] > large {
			large = nums[i]
		}
	}

	return large
}

func main() {
	nums := []int{7, 3, 12, 5}

	fmt.Println(largest(nums))
}
