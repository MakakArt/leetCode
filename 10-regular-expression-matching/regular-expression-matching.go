func isMatch(s string, p string) bool {
    isStarred := func(o int) bool {
        if o+1 < len(p) {
            return p[o+1] == '*'
        }
        return false
    }
    mem := make([][]int8, len(s) + 1)
    for i := 0; i < len(mem); i++ {
        mem[i] = make([]int8, len(p) + 1)
    }
    memoize := func(i, j int, success bool) bool {
        if success {
            mem[i][j] = 1
        } else {
            mem[i][j] = 2
        }
        return success
    }
    check := func(i, j int) (bool, bool) {
        switch mem[i][j] {
            case 1:
                return true, true
            case 2:
                return true, false
            default:
                return false, false
        }
    }
    var topDownRec func(i, j int) bool
    topDownRec = func(i, j int) bool {
        if j >= len(p) {
            return i >= len(s)
        }
        if f, r := check(i,j); f {
            return r
        }
        if i < len(s) && (s[i] == p[j] || p[j] == '.') {
            if isStarred(j) {
                return memoize(i, j, topDownRec(i+1, j) || topDownRec(i, j+2))
            } else {
                return memoize(i, j, topDownRec(i+1, j+1))
            }
        }
        return isStarred(j) && memoize(i, j, topDownRec(i, j+2))
    }
    return topDownRec(0, 0)
}