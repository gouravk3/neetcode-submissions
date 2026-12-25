func searchMatrix(matrix [][]int, target int) bool {
	low, high := 0, len(matrix) - 1
	i := -1
	for low <= high {
		mid := low + (high - low)/2

		if matrix[mid][0] <= target {
			if matrix[mid][0] == target {
				return true
			}
			if mid+1 >= len(matrix) || matrix[mid+1][0] > target {
				i = mid
				break
			} else {
				low = mid + 1
			}
		} else {
			high = mid - 1
		}
	}
	if i == - 1 {
		return false
	}

	low, high = 0, len(matrix[i]) - 1
	for low <= high {
		mid := low + (high - low)/2
		switch{
		case matrix[i][mid] == target:
			return true
		case matrix[i][mid] < target:
			low = mid + 1
		default:
			high = mid - 1
		}
	}

	return false
}

/* identify row
	- identify i
		- should be greater than or equal but less than the next row
		- 
now the row is identified x[i][j]
binary search that row

*/