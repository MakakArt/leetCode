func isMatch(s string, p string) bool {
    isStarred := func(o int) bool {
        if o+1 < len(p) {
            return p[o+1] == '*'
        }
        return false
    }
    var topDownRec func(path string, i, j int) bool
    topDownRec = func(path string, i, j int) bool {
        // fmt.Println(path, i, j)
        if j >= len(p) {
            return i >= len(s)
        }
        if i < len(s) && (s[i] == p[j] || p[j] == '.') {
            if isStarred(j) {
                return topDownRec("left", i+1, j) || topDownRec("right", i, j+2)
            } else {
                return topDownRec("mid", i+1, j+1)
            }
        }
        return isStarred(j) && topDownRec("skip", i, j+2)
    }
    return topDownRec("", 0, 0)
}