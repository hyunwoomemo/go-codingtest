package main

import "fmt"

func main() {
	arr := []int{1, 3, 4, 6, 9}
	// index := BinarySearchRecursive(arr, 9, 0, 4)
	insertPosition := FindInsertPosition(arr, 1)
	fmt.Println(insertPosition)
}

func BinarySearchRecursive(arr []int, target int, left int, right int) int {

	if left > right {
		return -1
	}

	mid := left + (right-left)/2

	if arr[mid] == target {
		return mid
	} else if arr[mid] > target {
		return BinarySearchRecursive(arr, target, left, mid-1)
	} else {
		return BinarySearchRecursive(arr, target, mid+1, right)
	}
}

func FindInsertPosition(arr []int, target int) int {
	left, right := 0, len(arr)

	for left < right {
		mid := left + (right-left)/2

		if arr[mid] < target {
			left = mid + 1
		} else {
			right = mid
		}
	}
	return left
}
