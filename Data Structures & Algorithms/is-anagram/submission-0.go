func isAnagram(s string, t string) bool {

    // Basic use case check both strings length
    if len(s)!=len(t) {
        return false
    }
    
    // sort s & t arrays
	sArray := []rune(s)
	sort.Slice(sArray, func(i, j int) bool {
		return sArray[i] < sArray[j]
	})
	tArray := []rune(t)
	sort.Slice(tArray, func(i, j int) bool {
		return tArray[i] < tArray[j]
	})

    // Loop through the arrays and check character by character 
    for i := 0; i < len(sArray); i++ {
		if sArray[i] != tArray[i] {
			return false
		}
	}
	return true
}