func topKFrequent(nums []int, k int) []int {
    // Step 1: Count frequency of each number
    count := make(map[int]int)
    for _, num := range nums {
        count[num]++
    }

    // Step 2: Create buckets indexed by frequency
    // Maximum frequency an element can have is len(nums)
    buckets := make([][]int, len(nums)+1)
    for num, freq := range count {
        buckets[freq] = append(buckets[freq], num)
    }

    // Step 3: Iterate backwards from highest frequency to gather top k elements
    res := make([]int, 0, k)
    for i := len(buckets) - 1; i >= 1; i-- {
        for _, num := range buckets[i] {
            res = append(res, num)
            if len(res) == k {
                return res
            }
        }
    }

    return res
}