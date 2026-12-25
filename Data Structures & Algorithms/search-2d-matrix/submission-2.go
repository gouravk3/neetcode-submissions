func searchMatrix(matrix [][]int, target int) bool {
	low, high := 0, len(matrix) - 1
	row := -1
	for low <= high {
		mid := low + (high - low)/2

		if matrix[mid][0] <= target {
			row = mid
			low = mid + 1
		} else {
			high = mid - 1
		}
	}
	if row == - 1 {
		return false
	}

	low, high = 0, len(matrix[row]) - 1
	for low <= high {
		mid := low + (high - low)/2
		switch{
		case matrix[row][mid] == target:
			return true
		case matrix[row][mid] < target:
			low = mid + 1
		default:
			high = mid - 1
		}
	}

	return false
}
