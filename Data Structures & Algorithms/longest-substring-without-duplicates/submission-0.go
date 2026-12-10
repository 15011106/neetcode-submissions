// Longest Substring Without Repeating Characters
// https://neetcode.io/problems/longest-substring-without-duplicates

func lengthOfLongestSubstring(s string) int {
    
    str := make(map[byte]bool)
    left := 0
    ans := 0
    
    for x := range s{
               
        for str[s[x]]{
            delete(str, s[left])
            left++
            }
        
        if _, ok:= str[s[x]]; !ok{
            str[s[x]] = true
            if x-left+1 > ans{
                ans = x-left+1
                }
            }
}
    return ans
    
}