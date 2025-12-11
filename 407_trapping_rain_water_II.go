package main

import (
	"fmt"
)

type block struct {
	height int
	row    int
	col    int
}

type minHeap struct {
	arr []block
}

func (mh *minHeap) insert(height, row, col int) {
	b := block{height: height, row: row, col: col}
	
	mh.arr = append(mh.arr, b)
	
	i := len(mh.arr) - 1

	for i > 0 {
		parent := (i - 1) / 2

		if mh.arr[parent].height < mh.arr[i].height {
			break
		}
		mh.arr[parent], mh.arr[i] = mh.arr[i], mh.arr[parent]
		i = parent
	}
}

func (mh *minHeap) extract() block {
	if len(mh.arr) == 0 {
		panic("empty arr")
	}
	b := mh.arr[0]

	n := len(mh.arr) - 1
	mh.arr[0], mh.arr[n] = mh.arr[n], mh.arr[0]
	mh.arr = append(mh.arr[:n])

	i := 0

	for {
		left := (i * 2) + 1
		right := (i * 2) + 2

		smallest := i

		if left < n && mh.arr[left].height < mh.arr[smallest].height {
			smallest = left
		}

		if right < n && mh.arr[right].height < mh.arr[smallest].height {
			smallest = right
		}

		if smallest == i {
			break
		}

		mh.arr[smallest], mh.arr[i] = mh.arr[i], mh.arr[smallest]
		i = smallest
	}

	return b
}

func trapRainWater2(heightMap [][]int) (total int) {

	var m, n int = len(heightMap), len(heightMap[0])

	if m < 3 || n < 3 {
		return 0
	}

	heap := minHeap{arr:make([]block, 0, (m*2)+(n*2))}

	visited := make([][]bool, m)

	for i := 0; i < m; i++ {
		visited[i] = make([]bool, n)

		if i == 0 || i == m-1 { // first and last row
			for j := range visited[i] {
				visited[i][j] = true
				heap.insert(heightMap[i][j], i, j)
			}
		} else { // first and last column
			visited[i][0] = true
			visited[i][n-1] = true
			heap.insert(heightMap[i][0], i, 0)
			heap.insert(heightMap[i][n-1], i, n-1)
		}
	}

	var level int 

	neighborHeightCheck := func(row, col int) { // check if current min node is the water entry point for the neighbors
		if row < 0 || col < 0 || row >= m || col >= n { // if the neighbor index is out of the matrix simply return
			return
		}

		if visited[row][col] { // if the neighbor has already been visited return it as is because water must have been already reached there or it might have another escape route   
			return
		}

		if heightMap[row][col] < level { // if the neighbor has a lower height than the water level then it's entry must be from the current node
			total += level - heightMap[row][col] // calculated water to be trapped
		}
		
		// add the node to the heap
		visited[row][col] = true
		heap.insert(heightMap[row][col], row, col)

	}

	for len(heap.arr) > 0 {

		min := heap.extract()

		if min.height > level {
			level = min.height
		}

		neighborHeightCheck(min.row - 1, min.col)
		neighborHeightCheck(min.row + 1, min.col)
		neighborHeightCheck(min.row, min.col + 1)
		neighborHeightCheck(min.row, min.col - 1)
	}

	return total
}

func TrapRainWater2Run() {

	// heightMap := [][]int{{1, 4, 3, 1, 3, 2}, {3, 2, 1, 3, 2, 4}, {2, 3, 3, 2, 3, 1}}
	// fmt.Println("Expected: 4, Got:", trapRainWater2(heightMap))
	
	heightMap := [][]int{{3, 3, 3, 3, 3}, {3, 2, 2, 2, 3}, {3, 2, 1, 2, 3}, {3, 2, 2, 2, 3}, {3, 3, 3, 3, 3}}
	fmt.Println("Expected: 10, Got:", trapRainWater2(heightMap))

}
