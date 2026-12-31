func isMatch(s string, p string) bool {
    isStarred := func(o int) bool {
        if o+1 < len(p) {
            return p[o+1] == '*'
        }
        return false
    }
    var topDownRec func(i, j int) bool
    topDownRec = func(i, j int) bool {
        if j >= len(p) {
            return i >= len(s)
        }
        if i < len(s) && (s[i] == p[j] || p[j] == '.') {
            if isStarred(j) {
                return topDownRec(i+1, j) || topDownRec(i, j+2)
            } else {
                return topDownRec(i+1, j+1)
            }
        }
        return isStarred(j) && topDownRec(i, j+2)
    }
    return topDownRec(0, 0)
}