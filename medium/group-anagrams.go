package medium

// https://leetcode.cn/problems/group-anagrams/description/


import (
	"strings"
)
func groupAnagrams(strs []string) [][]string {
    m := map[string][]string{}
    for _, str := range strs {
        code := encode(str)
        if len(m[code]) == 0 {
            m[code] = []string{str}
        } else {
            m[code] = append(m[code], str)
        }
    }
    var res [][]string
    for code := range m {
        res = append(res, m[code])
    }
    return res
}

func encode(str string) string {
    var s strings.Builder
    m := [26]int{}
    for i:=0; i<len(str); i++ {
        ch := str[i]
        m[ch-'a']++
    }
    for _, num := range m {
        s.WriteByte(byte(num))
    }
    return s.String()
}