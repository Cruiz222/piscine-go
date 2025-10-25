package piscine

func CountIf(f func(string) bool, tab []string) int {
    count := 0
    for _, element := range tab {
        if f(element) {
            count++
        }
    }
    return count
}


func IsNumeric(s string) bool {
    if len(s) == 0 {
        return false
    }
    for _, char := range s {
        if char < '0' || char > '9' {
            return false
        }
    }
    return true
}
