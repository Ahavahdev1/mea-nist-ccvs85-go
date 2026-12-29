package main

import (
    "fmt"
    "math"
    "math/big"
    "os"
    "reflect"
    "sort"
    "strconv"
    "strings"
    "time"
)

var (
    _ = fmt.Sprint
    _ = math.Abs
    _ = os.ReadFile
    _ = big.NewRat
    _ = reflect.ValueOf
    _ = sort.Strings
    _ = strconv.Atoi
    _ = strings.TrimSpace
    _ = time.Now
)

type CobolModFunc func(args ...interface{})

var cobolRegistry = map[string]CobolModFunc{}

func cobolRegister(name string, fn CobolModFunc) {
    cobolRegistry[strings.ToUpper(name)] = fn
}

func cobolMod(a, b int64) int64 {
    if b == 0 { return 0 }
    r := a % b
    if r < 0 && b > 0 { r += b }
    return r
}
func cobolAbs(a int64) int64 { if a < 0 { return -a }; return a }
func cobolMax(a, b int64) int64 { if a > b { return a }; return b }
func cobolMin(a, b int64) int64 { if a < b { return a }; return b }
func cobolIdx(i int64, n int) int {
    if n <= 0 { return 0 }
    if i < 1 { return 0 }
    idx := int(i - 1)
    if idx >= n { return n - 1 }
    return idx
}
func cobolSubstr(s string, start, length int64) string {
    st := int(start) - 1
    if st < 0 { st = 0 }
    if st >= len(s) { return "" }
    if length <= 0 { return s[st:] }
    end := st + int(length)
    if end > len(s) { end = len(s) }
    return s[st:end]
}
func cobolNumval(s string) int64 {
    v, _ := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
    return v
}
func cobolIsNumeric(v interface{}) bool {
    switch x := v.(type) {
    case int64:
        return true
    case string:
        t := strings.TrimSpace(x)
        if t == "" { return false }
        _, err := strconv.ParseInt(t, 10, 64)
        return err == nil
    }
    return false
}
func cobolCurrentDate() string { return time.Now().Format("2006010215040500") }
func cobolDateAddDays(curDate int64, daysToAdd int64, holidays ...int64) int64 {
    t, err := time.Parse("20060102", fmt.Sprintf("%08d", curDate))
    if err != nil { return curDate }
    hset := map[int64]bool{}
    for _, h := range holidays {
        if h > 0 { hset[h] = true }
    }
    rem := daysToAdd
    for rem > 0 {
        t = t.AddDate(0, 0, 1)
        dInt, _ := strconv.ParseInt(t.Format("20060102"), 10, 64)
        if t.Weekday() != time.Sunday && t.Weekday() != time.Saturday && !hset[dInt] {
            rem--
        }
    }
    v, _ := strconv.ParseInt(t.Format("20060102"), 10, 64)
    return v
}
func cobolSetSubstr(dst interface{}, start, length int64, val string) {
    if sp, ok := dst.(*string); ok {
        st := int(start) - 1
        if st < 0 { st = 0 }
        end := st + int(length)
        if length <= 0 { end = st + len(val) }
        b := []byte(*sp)
        for len(b) < end { b = append(b, ' ') }
        for i := 0; i < end-st; i++ {
            if i < len(val) { b[st+i] = val[i] } else { b[st+i] = ' ' }
        }
        *sp = string(b)
        return
    }
    var leaves []reflect.Value
    collectLeafVals(reflect.ValueOf(dst), &leaves)
    if len(leaves) == 0 || !leaves[0].CanSet() { return }
    if leaves[0].Kind() == reflect.String {
        s := leaves[0].String()
        cobolSetSubstr(&s, start, length, val)
        leaves[0].SetString(s)
    } else if leaves[0].Kind() == reflect.Int64 {
        v, _ := strconv.ParseInt(strings.TrimSpace(val), 10, 64)
        leaves[0].SetInt(v)
    }
}
func cobolFillCurrentDate(dstPtr interface{}, widths ...int) {
    s := time.Now().Format("2006010215040500") + "+0000"
    var leaves []reflect.Value
    collectLeafVals(reflect.ValueOf(dstPtr), &leaves)
    pos := 0
    for i := 0; i < len(leaves); i++ {
        w := 0
        if i < len(widths) && widths[i] > 0 { w = widths[i] }
        if w <= 0 {
            if len(leaves) == 1 { w = 8 } else if i == 0 { w = 4 } else { w = 2 }
        }
        if pos >= len(s) { break }
        end := pos + w
        if end > len(s) { end = len(s) }
        chunk := s[pos:end]
        pos = end
        if leaves[i].CanSet() && leaves[i].Kind() == reflect.Int64 {
            v, _ := strconv.ParseInt(strings.TrimSpace(chunk), 10, 64)
            leaves[i].SetInt(v)
        } else if leaves[i].CanSet() && leaves[i].Kind() == reflect.String {
            leaves[i].SetString(chunk)
        }
    }
}

func cobolIntOfDate(d int64) int64 {
    if d <= 0 { return 0 }
    y := d / 10000
    m := (d / 100) % 100
    day := d % 100
    if m < 1 || m > 12 || day < 1 || day > 31 { return 0 }
    if m <= 2 { y-- }
    era := y / 400
    if y < 0 && y%400 != 0 { era-- }
    yoe := y - era*400
    mp := m - 3
    if m <= 2 { mp = m + 9 }
    doy := (153*mp+2)/5 + day - 1
    doe := yoe*365 + yoe/4 - yoe/100 + doy
    return era*146097 + doe - 719468 + 134775
}
func cobolDateOfInt(n int64) int64 {
    if n <= 0 { return 0 }
    z := (n - 134775) + 719468
    era := z / 146097
    if z < 0 && z%146097 != 0 { era-- }
    doe := z - era*146097
    yoe := (doe - doe/1460 + doe/36524 - doe/146096) / 365
    y := yoe + era*400
    doy := doe - (365*yoe + yoe/4 - yoe/100)
    mp := (5*doy + 2) / 153
    day := doy - (153*mp+2)/5 + 1
    m := mp + 3
    if mp >= 10 { m = mp - 9 }
    if m <= 2 { y++ }
    return y*10000 + m*100 + day
}

// --- Fixed-point big.Rat math ---
func cPow10(s int) *big.Int {
    p := big.NewInt(1)
    ten := big.NewInt(10)
    for i := 0; i < s; i++ { p.Mul(p, ten) }
    return p
}
func cRat(val int64, scale int) *big.Rat {
    if scale <= 0 { return new(big.Rat).SetInt64(val) }
    return new(big.Rat).SetFrac(big.NewInt(val), cPow10(scale))
}
func cRatLit(lit string) *big.Rat {
    r, ok := new(big.Rat).SetString(strings.TrimSpace(lit))
    if !ok { return new(big.Rat) }
    return r
}
func cRatAdd(a, b *big.Rat) *big.Rat { return new(big.Rat).Add(a, b) }
func cRatSub(a, b *big.Rat) *big.Rat { return new(big.Rat).Sub(a, b) }
func cRatMul(a, b *big.Rat) *big.Rat { return new(big.Rat).Mul(a, b) }
func cRatDiv(a, b *big.Rat) *big.Rat {
    if b.Sign() == 0 { return new(big.Rat) }
    return new(big.Rat).Quo(a, b)
}
func cRatNeg(a *big.Rat) *big.Rat { return new(big.Rat).Neg(a) }
func cToInt(r *big.Rat, targetScale int, rounded bool, maxAbs int64, sizeErr *bool) int64 {
    scaled := new(big.Rat).Mul(r, new(big.Rat).SetInt(cPow10(targetScale)))
    num := new(big.Int).Set(scaled.Num())
    den := new(big.Int).Set(scaled.Denom())
    q, rem := new(big.Int), new(big.Int)
    q.QuoRem(num, den, rem)
    if rounded && rem.Sign() != 0 {
        absRem := new(big.Int).Abs(rem)
        absRem.Mul(absRem, big.NewInt(2))
        if absRem.Cmp(den) >= 0 {
            if scaled.Sign() >= 0 { q.Add(q, big.NewInt(1)) } else { q.Sub(q, big.NewInt(1)) }
        }
    }
    if !q.IsInt64() {
        *sizeErr = true
        return 0
    }
    v := q.Int64()
    if maxAbs > 0 && (v > maxAbs || v < -maxAbs) {
        *sizeErr = true
        return 0
    }
    *sizeErr = false
    return v
}
func cRescale(val int64, fromScale, toScale int) int64 {
    if fromScale == toScale { return val }
    var dummy bool
    return cToInt(cRat(val, fromScale), toScale, false, 0, &dummy)
}
func cAssignInt(dst *int64, newVal int64, maxAbs int64, sizeErr *bool) {
    if maxAbs > 0 && (newVal > maxAbs || newVal < -maxAbs) {
        *sizeErr = true
        return
    }
    *sizeErr = false
    *dst = newVal
}

// --- Reflect-based Cross-Module Marshaler ---
func collectLeafVals(v reflect.Value, out *[]reflect.Value) {
    for v.Kind() == reflect.Ptr { if v.IsNil() { return }; v = v.Elem() }
    switch v.Kind() {
    case reflect.Struct:
        for i := 0; i < v.NumField(); i++ { collectLeafVals(v.Field(i), out) }
    case reflect.Array, reflect.Slice:
        for i := 0; i < v.Len(); i++ { collectLeafVals(v.Index(i), out) }
    default:
        *out = append(*out, v)
    }
}

func cobolGroupStr(v interface{}) string {
    if s, ok := v.(string); ok { return s }
    var leaves []reflect.Value
    collectLeafVals(reflect.ValueOf(v), &leaves)
    var sb strings.Builder
    for _, lv := range leaves {
        sb.WriteString(fmt.Sprint(lv.Interface()))
    }
    return sb.String()
}
func cobolCopyStruct(srcPtr, dstPtr interface{}) {
    var sLeaves, dLeaves []reflect.Value
    collectLeafVals(reflect.ValueOf(srcPtr), &sLeaves)
    collectLeafVals(reflect.ValueOf(dstPtr), &dLeaves)
    n := len(sLeaves)
    if len(dLeaves) < n { n = len(dLeaves) }
    for i := 0; i < n; i++ {
        sv, dv := sLeaves[i], dLeaves[i]
        if dv.CanSet() && sv.Type() == dv.Type() {
            dv.Set(sv)
        }
    }
}


// --- IMS DL/I Hierarchical DB Runtime (CBLTDLI) ---
type imsNode struct {
    segName  string
    key      string
    fields   []interface{}
    parent   *imsNode
    children []*imsNode
}
type imsPCBState struct {
    root         *imsNode
    cursor       *imsNode
    parentAnchor *imsNode
}
var imsDBMap = map[string]*imsPCBState{}
var imsTraceLog []string

func imsReset() {
    imsDBMap = map[string]*imsPCBState{}
    imsTraceLog = nil
}
func imsGetState(dbName string) *imsPCBState {
    st, ok := imsDBMap[dbName]
    if !ok {
        st = &imsPCBState{root: &imsNode{segName: "__ROOT__"}}
        imsDBMap[dbName] = st
    }
    return st
}
func imsNormKey(k string) string {
    s := strings.TrimSpace(k)
    if v, err := strconv.ParseInt(s, 10, 64); err == nil {
        return strconv.FormatInt(v, 10)
    }
    return s
}
func imsExtractFields(ptr interface{}) ([]interface{}, string) {
    var leaves []reflect.Value
    collectLeafVals(reflect.ValueOf(ptr), &leaves)
    vals := make([]interface{}, len(leaves))
    for i, lv := range leaves {
        vals[i] = lv.Interface()
    }
    k := ""
    if len(vals) > 0 { k = imsNormKey(fmt.Sprint(vals[0])) }
    return vals, k
}
func imsWriteFields(ptr interface{}, vals []interface{}) {
    var leaves []reflect.Value
    collectLeafVals(reflect.ValueOf(ptr), &leaves)
    for i := 0; i < len(leaves) && i < len(vals); i++ {
        if leaves[i].CanSet() {
            rv := reflect.ValueOf(vals[i])
            if rv.Type() == leaves[i].Type() {
                leaves[i].Set(rv)
            }
        }
    }
}
func imsParseSSA(raw string) (seg string, hasQual bool, qualVal string) {
    s := strings.TrimSpace(raw)
    if idx := strings.Index(s, "("); idx != -1 {
        seg = strings.TrimSpace(s[:idx])
        inner := s[idx+1:]
        if end := strings.Index(inner, ")"); end != -1 {
            inner = inner[:end]
        }
        if eq := strings.Index(inner, "="); eq != -1 {
            hasQual = true
            qualVal = imsNormKey(inner[eq+1:])
        }
        return
    }
    seg = strings.TrimSpace(strings.Split(s, " ")[0])
    return
}
func imsMatchNode(n *imsNode, seg string, hasQual bool, qualVal string) bool {
    if seg != "" && n.segName != seg { return false }
    if hasQual && n.key != qualVal { return false }
    return true
}
func imsFindChain(cur *imsNode, ssas []string) *imsNode {
    if len(ssas) == 0 { return cur }
    seg, hq, qv := imsParseSSA(ssas[0])
    for _, ch := range cur.children {
        if imsMatchNode(ch, seg, hq, qv) {
            if len(ssas) == 1 { return ch }
            if found := imsFindChain(ch, ssas[1:]); found != nil { return found }
        }
    }
    return nil
}
func imsPreOrder(n *imsNode, out *[]*imsNode) {
    for _, ch := range n.children {
        *out = append(*out, ch)
        imsPreOrder(ch, out)
    }
}
func imsIsDescendant(ancestor, node *imsNode) bool {
    for cur := node; cur != nil; cur = cur.parent {
        if cur == ancestor { return true }
    }
    return false
}
func imsDumpTree(dbName string) string {
    st := imsGetState(dbName)
    var sb strings.Builder
    var walk func(n *imsNode, depth int)
    walk = func(n *imsNode, depth int) {
        for _, ch := range n.children {
            sb.WriteString(fmt.Sprintln(fmt.Sprintf("%s[%s key=%s]", strings.Repeat("  ", depth), ch.segName, ch.key), ch.fields))
            walk(ch, depth+1)
        }
    }
    walk(st.root, 0)
    return sb.String()
}
func cobolDliDispatch(args ...interface{}) {
    if len(args) < 3 { return }
    var fnRaw string
    imsWriteFields(&fnRaw, []interface{}{})
    var fnLeaves []reflect.Value
    collectLeafVals(reflect.ValueOf(args[0]), &fnLeaves)
    op := ""
    if len(fnLeaves) > 0 { op = strings.TrimSpace(fmt.Sprint(fnLeaves[0].Interface())) }

    var pcbLeaves []reflect.Value
    collectLeafVals(reflect.ValueOf(args[1]), &pcbLeaves)
    if len(pcbLeaves) < 5 { return }
    dbName := strings.TrimSpace(fmt.Sprint(pcbLeaves[0].Interface()))
    if dbName == "" { dbName = "BANKDB" }
    st := imsGetState(dbName)

    setPcb := func(lvl, status, seg string) {
        if pcbLeaves[1].CanSet() { pcbLeaves[1].SetString(lvl) }
        if pcbLeaves[2].CanSet() { pcbLeaves[2].SetString(status) }
        if pcbLeaves[4].CanSet() { pcbLeaves[4].SetString(seg) }
    }
    var ssas []string
    for _, a := range args[3:] {
        if a == nil { continue }
        var sl []reflect.Value
        collectLeafVals(reflect.ValueOf(a), &sl)
        if len(sl) > 0 {
            sv := strings.TrimSpace(fmt.Sprint(sl[0].Interface()))
            if sv != "" { ssas = append(ssas, sv) }
        }
    }
    ioPtr := args[2]
    statusOut := "  "
    segOut := ""

    switch op {
    case "ISRT":
        if len(ssas) == 0 { statusOut = "AJ"; break }
        parent := st.root
        if len(ssas) > 1 {
            parent = imsFindChain(st.root, ssas[:len(ssas)-1])
            if parent == nil { statusOut = "GE"; break }
        }
        seg, _, _ := imsParseSSA(ssas[len(ssas)-1])
        vals, key := imsExtractFields(ioPtr)
        dup := false
        for _, ch := range parent.children {
            if ch.segName == seg && ch.key == key { dup = true; break }
        }
        if dup { statusOut = "II"; break }
        nd := &imsNode{segName: seg, key: key, fields: vals, parent: parent}
        parent.children = append(parent.children, nd)
        st.cursor = nd
        if len(ssas) == 1 { st.parentAnchor = nd }
        segOut = seg
        setPcb(fmt.Sprintf("%02d", len(ssas)), "  ", segOut)

    case "GU":
        nd := imsFindChain(st.root, ssas)
        if nd == nil {
            st.cursor = nil
            statusOut = "GE"
            setPcb("00", "GE", "")
        } else {
            st.cursor = nd
            st.parentAnchor = nd
            imsWriteFields(ioPtr, nd.fields)
            segOut = nd.segName
            setPcb(fmt.Sprintf("%02d", len(ssas)), "  ", segOut)
        }

    case "GNP":
        if st.parentAnchor == nil { statusOut = "GP"; setPcb("00", "GP", ""); break }
        var list []*imsNode
        imsPreOrder(st.parentAnchor, &list)
        startIdx := 0
        if st.cursor != nil && st.cursor != st.parentAnchor && imsIsDescendant(st.parentAnchor, st.cursor) {
            for i, x := range list {
                if x == st.cursor { startIdx = i + 1; break }
            }
        }
        var seg string; var hq bool; var qv string
        if len(ssas) > 0 { seg, hq, qv = imsParseSSA(ssas[len(ssas)-1]) }
        var found *imsNode
        for i := startIdx; i < len(list); i++ {
            if imsMatchNode(list[i], seg, hq, qv) { found = list[i]; break }
        }
        if found == nil {
            statusOut = "GE"
            setPcb("00", "GE", "")
        } else {
            st.cursor = found // NAO sobrescreve parentAnchor!
            imsWriteFields(ioPtr, found.fields)
            segOut = found.segName
            setPcb("02", "  ", segOut)
        }

    case "GN":
        var list []*imsNode
        imsPreOrder(st.root, &list)
        startIdx := 0
        if st.cursor != nil {
            for i, x := range list {
                if x == st.cursor { startIdx = i + 1; break }
            }
        }
        var seg string; var hq bool; var qv string
        if len(ssas) > 0 { seg, hq, qv = imsParseSSA(ssas[len(ssas)-1]) }
        var found *imsNode
        for i := startIdx; i < len(list); i++ {
            if imsMatchNode(list[i], seg, hq, qv) { found = list[i]; break }
        }
        if found == nil {
            statusOut = "GB"
            setPcb("00", "GB", "")
        } else {
            st.cursor = found
            st.parentAnchor = found
            imsWriteFields(ioPtr, found.fields)
            segOut = found.segName
            setPcb("01", "  ", segOut)
        }

    case "REPL":
        if st.cursor == nil { statusOut = "DJ"; setPcb("00", "DJ", ""); break }
        vals, _ := imsExtractFields(ioPtr)
        st.cursor.fields = vals
        segOut = st.cursor.segName
        setPcb("02", "  ", segOut)

    case "DLET":
        if st.cursor == nil || st.cursor.parent == nil { statusOut = "DJ"; setPcb("00", "DJ", ""); break }
        par := st.cursor.parent
        for i, ch := range par.children {
            if ch == st.cursor {
                par.children = append(par.children[:i], par.children[i+1:]...)
                break
            }
        }
        segOut = st.cursor.segName
        st.cursor = nil
        setPcb("02", "  ", segOut)
    }
    imsTraceLog = append(imsTraceLog, fmt.Sprintf("[TRACE DLI] op=%-4s ssa=%v -> status=%q seg=%s", op, ssas, statusOut, segOut))
}
func init() { cobolRegister("CBLTDLI", cobolDliDispatch) }

func cobolCall(mod string, args ...interface{}) {
    fn, ok := cobolRegistry[strings.ToUpper(mod)]
    if !ok { return }
    fn(args...)
}

// --- In-Memory ISAM Store for FILEIO0 ---
type cobolIsamTable struct {
    rows   map[string]string
    keys   []string
    cursor int
}
var cobolIsamDB = map[string]*cobolIsamTable{}

var cobolWsResets []func()
func cobolRegisterReset(fn func()) { cobolWsResets = append(cobolWsResets, fn) }
func cobolIsamReset() { cobolIsamDB = map[string]*cobolIsamTable{}; for _, fn := range cobolWsResets { fn() } }
func getTable(name string) *cobolIsamTable {
    t, ok := cobolIsamDB[name]
    if !ok {
        t = &cobolIsamTable{rows: map[string]string{}, cursor: -1}
        cobolIsamDB[name] = t
    }
    return t
}
func rebuildKeys(t *cobolIsamTable) {
    t.keys = t.keys[:0]
    for k := range t.rows { t.keys = append(t.keys, k) }
    sort.Strings(t.keys)
}

// --- Generic COBOL File I/O + Zoned Decimal Overpunch Codec ---
func cobolParseZoned(s string) int64 {
    t := strings.TrimSpace(s)
    if t == "" { return 0 }
    sign := int64(1)
    b := []byte(t)
    last := b[len(b)-1]
    switch {
    case last == '{':
        b[len(b)-1] = '0'
    case last >= 'A' && last <= 'I':
        b[len(b)-1] = '1' + (last - 'A')
    case last == '}':
        b[len(b)-1] = '0'; sign = -1
    case last >= 'J' && last <= 'R':
        b[len(b)-1] = '1' + (last - 'J'); sign = -1
    }
    v, err := strconv.ParseInt(string(b), 10, 64)
    if err != nil { return 0 }
    return v * sign
}
func cobolFormatZoned(val int64, width int, signed bool) string {
    if width <= 0 { return fmt.Sprint(val) }
    neg := val < 0
    av := val
    if av < 0 { av = -av }
    s := fmt.Sprintf("%0*d", width, av)
    if len(s) > width { s = s[len(s)-width:] }
    if signed && len(s) > 0 {
        b := []byte(s)
        d := b[len(b)-1] - '0'
        if neg {
            if d == 0 { b[len(b)-1] = '}' } else { b[len(b)-1] = 'J' + (d - 1) }
        } else {
            if d == 0 { b[len(b)-1] = '{' } else { b[len(b)-1] = 'A' + (d - 1) }
        }
        return string(b)
    }
    return s
}
func cobolUnpackFixed(line string, dstPtr interface{}, widths []int, signed []bool) {
    var leaves []reflect.Value
    collectLeafVals(reflect.ValueOf(dstPtr), &leaves)
    pos := 0
    for i := 0; i < len(leaves) && i < len(widths); i++ {
        w := widths[i]
        if w <= 0 { continue }
        chunk := ""
        if pos < len(line) {
            end := pos + w
            if end > len(line) {
                chunk = line[pos:] + strings.Repeat(" ", end-len(line))
            } else {
                chunk = line[pos:end]
            }
        } else {
            chunk = strings.Repeat(" ", w)
        }
        pos += w
        if !leaves[i].CanSet() { continue }
        if leaves[i].Kind() == reflect.Int64 {
            leaves[i].SetInt(cobolParseZoned(chunk))
        } else if leaves[i].Kind() == reflect.String {
            leaves[i].SetString(chunk)
        }
    }
}
func cobolPackFixed(srcPtr interface{}, widths []int, signed []bool) string {
    var leaves []reflect.Value
    collectLeafVals(reflect.ValueOf(srcPtr), &leaves)
    var sb strings.Builder
    for i := 0; i < len(leaves) && i < len(widths); i++ {
        w := widths[i]
        if w <= 0 { continue }
        sig := false
        if i < len(signed) { sig = signed[i] }
        if leaves[i].Kind() == reflect.Int64 {
            sb.WriteString(cobolFormatZoned(leaves[i].Int(), w, sig))
        } else if leaves[i].Kind() == reflect.String {
            s := leaves[i].String()
            if len(s) >= w { sb.WriteString(s[:w]) } else { sb.WriteString(s + strings.Repeat(" ", w-len(s))) }
        }
    }
    return sb.String()
}
func cobolSetFileStatus(stPtr interface{}, code string) {
    if stPtr == nil { return }
    var leaves []reflect.Value
    collectLeafVals(reflect.ValueOf(stPtr), &leaves)
    if len(leaves) == 1 && leaves[0].CanSet() && leaves[0].Kind() == reflect.String {
        leaves[0].SetString(code)
    } else if len(leaves) >= 2 {
        if leaves[0].CanSet() && leaves[0].Kind() == reflect.String && len(code) >= 1 { leaves[0].SetString(code[0:1]) }
        if leaves[1].CanSet() && leaves[1].Kind() == reflect.String && len(code) >= 2 { leaves[1].SetString(code[1:2]) }
    }
}

type cobolGenFile struct {
    dd        string
    isIndexed bool
    isRandom  bool
    mode      string
    pkOff     int
    pkLen     int
    akOff     int
    akLen     int
    rows      []string
    pkMap     map[string]int
    akMap     map[string][]int
    cursor    int
    lastIdx   int
}
var cobolGenFiles = map[string]*cobolGenFile{}

func cobolSliceKey(line string, off, length int) string {
    if length <= 0 || off+length > len(line) { return "" }
    return line[off : off+length]
}
func cobolRebuildGenIdx(gf *cobolGenFile) {
    gf.pkMap = map[string]int{}
    gf.akMap = map[string][]int{}
    for i, r := range gf.rows {
        if gf.pkLen > 0 {
            pk := cobolSliceKey(r, gf.pkOff, gf.pkLen)
            gf.pkMap[pk] = i
        }
        if gf.akLen > 0 {
            ak := cobolSliceKey(r, gf.akOff, gf.akLen)
            gf.akMap[ak] = append(gf.akMap[ak], i)
        }
    }
}
func cobolGenOpen(fileName, dd, mode string, isIndexed, isRandom bool, pkOff, pkLen, akOff, akLen int, statusPtr interface{}) {
    gf := &cobolGenFile{
        dd: dd, isIndexed: isIndexed, isRandom: isRandom, mode: mode,
        pkOff: pkOff, pkLen: pkLen, akOff: akOff, akLen: akLen,
        pkMap: map[string]int{}, akMap: map[string][]int{}, lastIdx: -1,
    }
    path := os.Getenv("COBOL_DD_" + strings.ToUpper(dd))
    if (mode == "INPUT" || mode == "I-O") && path != "" {
        if raw, err := os.ReadFile(path); err == nil {
            for _, ln := range strings.Split(strings.ReplaceAll(string(raw), string([]byte{13, 10}), string([]byte{10})), string([]byte{10})) {
                if ln != "" { gf.rows = append(gf.rows, ln) }
            }
            cobolRebuildGenIdx(gf)
        } else if mode == "INPUT" {
            cobolSetFileStatus(statusPtr, "35")
            cobolGenFiles[fileName] = gf
            return
        }
    }
    cobolGenFiles[fileName] = gf
    cobolSetFileStatus(statusPtr, "00")
}
func cobolGenClose(fileName string, statusPtr interface{}) {
    gf, ok := cobolGenFiles[fileName]
    if !ok { cobolSetFileStatus(statusPtr, "00"); return }
    if gf.mode == "OUTPUT" || gf.mode == "I-O" {
        outPath := os.Getenv("COBOL_OUT_" + strings.ToUpper(gf.dd))
        if outPath == "" && gf.mode == "OUTPUT" { outPath = os.Getenv("COBOL_DD_" + strings.ToUpper(gf.dd)) }
        if outPath != "" {
            _ = os.WriteFile(outPath, []byte(strings.Join(gf.rows, string([]byte{10}))+string([]byte{10})), 0644)
        }
    }
    cobolSetFileStatus(statusPtr, "00")
}
func cobolGenRead(fileName string, dstPtr interface{}, widths []int, signed []bool, keyPtr interface{}, kWidths []int, kSigned []bool, useAlt bool, statusPtr interface{}, ioErr *bool) {
    gf, ok := cobolGenFiles[fileName]
    if !ok { cobolSetFileStatus(statusPtr, "47"); *ioErr = true; return }
    *ioErr = false
    if gf.isIndexed && (gf.isRandom || useAlt) && keyPtr != nil {
        kStr := cobolPackFixed(keyPtr, kWidths, kSigned)
        idx := -1
        if useAlt {
            if lst := gf.akMap[kStr]; len(lst) > 0 { idx = lst[0] }
        } else {
            if i, exists := gf.pkMap[kStr]; exists { idx = i }
        }
        if idx < 0 || idx >= len(gf.rows) {
            cobolSetFileStatus(statusPtr, "23"); *ioErr = true; return
        }
        gf.lastIdx = idx
        cobolUnpackFixed(gf.rows[idx], dstPtr, widths, signed)
        cobolSetFileStatus(statusPtr, "00")
        return
    }
    if gf.cursor >= len(gf.rows) {
        cobolSetFileStatus(statusPtr, "10"); *ioErr = true; return
    }
    gf.lastIdx = gf.cursor
    cobolUnpackFixed(gf.rows[gf.cursor], dstPtr, widths, signed)
    gf.cursor++
    cobolSetFileStatus(statusPtr, "00")
}
func cobolGenWrite(fileName string, srcPtr interface{}, widths []int, signed []bool, isRewrite bool, statusPtr interface{}, ioErr *bool) {
    gf, ok := cobolGenFiles[fileName]
    if !ok { cobolSetFileStatus(statusPtr, "48"); *ioErr = true; return }
    *ioErr = false
    rec := cobolPackFixed(srcPtr, widths, signed)
    if gf.isIndexed && gf.pkLen > 0 {
        pk := cobolSliceKey(rec, gf.pkOff, gf.pkLen)
        if isRewrite {
            if idx, exists := gf.pkMap[pk]; exists {
                gf.rows[idx] = rec
                cobolRebuildGenIdx(gf)
                cobolSetFileStatus(statusPtr, "00")
                return
            }
            cobolSetFileStatus(statusPtr, "23"); *ioErr = true; return
        }
        if _, exists := gf.pkMap[pk]; exists {
            cobolSetFileStatus(statusPtr, "22"); *ioErr = true; return
        }
        gf.rows = append(gf.rows, rec)
        cobolRebuildGenIdx(gf)
        cobolSetFileStatus(statusPtr, "00")
        return
    }
    gf.rows = append(gf.rows, rec)
    cobolSetFileStatus(statusPtr, "00")
}

func cobolIsamOp(op, table, key string, data *string, status *string, ioErr *bool, keyOut ...*string) {
    t := getTable(table)
    *ioErr = false
    switch op {
    case "OPEN":
        *status = "00"
    case "CLOSE":
        *status = "00"
    case "WRITE":
        if _, exists := t.rows[key]; exists {
            *status = "22"; *ioErr = true; return
        }
        t.rows[key] = *data
        *status = "00"
    case "REWRITE":
        if _, exists := t.rows[key]; !exists {
            *status = "23"; *ioErr = true; return
        }
        t.rows[key] = *data
        *status = "00"
    case "DELETE":
        if _, exists := t.rows[key]; !exists {
            *status = "23"; *ioErr = true; return
        }
        delete(t.rows, key)
        *status = "00"
    case "READ":
        val, exists := t.rows[key]
        if !exists {
            *status = "23"; *ioErr = true; return
        }
        *data = val
        *status = "00"
    case "START":
        rebuildKeys(t)
        t.cursor = -1
        for i, k := range t.keys {
            if k >= key {
                t.cursor = i
                *status = "00"
                return
            }
        }
        *status = "23"; *ioErr = true
    case "READ_NEXT":
        if t.cursor < 0 || t.cursor >= len(t.keys) {
            *status = "10"; *ioErr = true; return
        }
        k := t.keys[t.cursor]
        t.cursor++
        *data = t.rows[k]
        *status = "00"
        if len(keyOut) > 0 && keyOut[0] != nil { *keyOut[0] = k }
    }
}

type WorkingStorage struct {
    FdAcctfileRec FdAcctfileRec
    OutAcctRec OutAcctRec
    ArrArrayRec ArrArrayRec
    VbrRec string
    AccountRecord AccountRecord
    CodatecnRec CodatecnRec
    AcctfileStatus AcctfileStatus
    OutfileStatus OutfileStatus
    ArryfileStatus ArryfileStatus
    VbrcfileStatus VbrcfileStatus
    IoStatus IoStatus
    TwoBytesBinary int64
    TwoBytesAlpha TwoBytesAlpha
    IoStatus04 IoStatus04
    ApplResult int64
    EndOfFile string
    Abcode int64
    Timing int64
    WsRecdLen int64
    VbrcRec1 VbrcRec1
    VbrcRec2 VbrcRec2
    WsAcctReissueDate WsAcctReissueDate
    WsReissueDate string
}

type FdAcctfileRec struct {
    FdAcctId int64
    FdAcctData string
}

type OutAcctRec struct {
    OutAcctId int64
    OutAcctActiveStatus string
    OutAcctCurrBal int64
    OutAcctCreditLimit int64
    OutAcctCashCreditLimit int64
    OutAcctOpenDate string
    OutAcctExpiraionDate string
    OutAcctReissueDate string
    OutAcctCurrCycCredit int64
    OutAcctCurrCycDebit int64
    OutAcctGroupId string
}

type ArrArrayRec_ArrAcctBal struct {
    ArrAcctCurrBal int64
    ArrAcctCurrCycDebit int64
}

type ArrArrayRec struct {
    ArrAcctId int64
    ArrAcctBal [5]ArrArrayRec_ArrAcctBal
    ArrFiller string
}

type AccountRecord struct {
    AcctId int64
    AcctActiveStatus string
    AcctCurrBal int64
    AcctCreditLimit int64
    AcctCashCreditLimit int64
    AcctOpenDate string
    AcctExpiraionDate string
    AcctReissueDate string
    AcctCurrCycCredit int64
    AcctCurrCycDebit int64
    AcctAddrZip string
    AcctGroupId string
    Filler1 string
}

type CodatecnRec_CodatecnInRec_Codatecn1inp struct {
    Codatecn1yyyy string
    Codatecn1mm string
    Codatecn1dd string
    Codatecn1fil string
}

type CodatecnRec_CodatecnInRec_Codatecn2inp struct {
    Codatecn1oYyyy string
    Codatecn1iS1 string
    Codatecn1mm string
    Codatecn1iS2 string
    Codatecn2yy string
    Codatecn2fil string
}

type CodatecnRec_CodatecnInRec struct {
    CodatecnType string
    CodatecnInpDate string
    Codatecn1inp CodatecnRec_CodatecnInRec_Codatecn1inp
    Codatecn2inp CodatecnRec_CodatecnInRec_Codatecn2inp
}

type CodatecnRec_CodatecnOutRec_Codatecn1out struct {
    Codatecn1oYyyy string
    Codatecn1oS1 string
    Codatecn1oMm string
    Codatecn1oS2 string
    Codatecn1oDd string
    Codatecn1ofil string
}

type CodatecnRec_CodatecnOutRec_Codatecn2out struct {
    Codatecn2oYyyy string
    Codatecn2oMm string
    Codatecn2oDd string
    Codatecn2ofil string
}

type CodatecnRec_CodatecnOutRec struct {
    CodatecnOuttype string
    Codatecn0utDate string
    Codatecn1out CodatecnRec_CodatecnOutRec_Codatecn1out
    Codatecn2out CodatecnRec_CodatecnOutRec_Codatecn2out
}

type CodatecnRec struct {
    CodatecnInRec CodatecnRec_CodatecnInRec
    CodatecnOutRec CodatecnRec_CodatecnOutRec
    CodatecnErrorMsg string
}

type AcctfileStatus struct {
    AcctfileStat1 string
    AcctfileStat2 string
}

type OutfileStatus struct {
    OutfileStat1 string
    OutfileStat2 string
}

type ArryfileStatus struct {
    ArryfileStat1 string
    ArryfileStat2 string
}

type VbrcfileStatus struct {
    VbrcfileStat1 string
    VbrcfileStat2 string
}

type IoStatus struct {
    IoStat1 string
    IoStat2 string
}

type TwoBytesAlpha struct {
    TwoBytesLeft string
    TwoBytesRight string
}

type IoStatus04 struct {
    IoStatus0401 int64
    IoStatus0403 int64
}

type VbrcRec1 struct {
    Vb1AcctId int64
    Vb1AcctActiveStatus string
}

type VbrcRec2 struct {
    Vb2AcctId int64
    Vb2AcctCurrBal int64
    Vb2AcctCreditLimit int64
    Vb2AcctReissueYyyy string
}

type WsAcctReissueDate struct {
    WsAcctReissueYyyy string
    WsFiller1 string
    WsAcctReissueMm string
    WsFiller2 string
    WsAcctReissueDd string
}


func Executar_Cbact01c() {
    var ws WorkingStorage
    ws.IoStatus04.IoStatus0401 = 0
    ws.IoStatus04.IoStatus0403 = 0
    ws.EndOfFile = "N"
    _ = ws
    var returnCode int64; _ = returnCode

    goback := false; _ = goback
    cobolSizeErr := false; _ = cobolSizeErr
    cobolIoErr := false; _ = cobolIoErr
    var para_f1000AcctfileGetNext, para_f1100DisplayAcctRecord, para_f1300PopulAcctRecord, para_wsReissueDate, para_f1350WriteAcctRecord, para_f1400PopulArrayRecord, para_f1450WriteArryRecord, para_f1500PopulVbrcRecord, para_vb2AcctId, para_f1550WriteVb1Record, para_f1575WriteVb2Record, para_f0000AcctfileOpen, para_f2000OutfileOpen, para_f3000ArrfileOpen, para_f4000VbrfileOpen, para_f9000AcctfileClose, para_f9999AbendProgram, para_f9910DisplayIoStatus func()
    _ = para_f1000AcctfileGetNext
    _ = para_f1100DisplayAcctRecord
    _ = para_f1300PopulAcctRecord
    _ = para_wsReissueDate
    _ = para_f1350WriteAcctRecord
    _ = para_f1400PopulArrayRecord
    _ = para_f1450WriteArryRecord
    _ = para_f1500PopulVbrcRecord
    _ = para_vb2AcctId
    _ = para_f1550WriteVb1Record
    _ = para_f1575WriteVb2Record
    _ = para_f0000AcctfileOpen
    _ = para_f2000OutfileOpen
    _ = para_f3000ArrfileOpen
    _ = para_f4000VbrfileOpen
    _ = para_f9000AcctfileClose
    _ = para_f9999AbendProgram
    _ = para_f9910DisplayIoStatus
    para_f1000AcctfileGetNext = func() {
        cobolGenRead("ACCTFILE-FILE", &ws.AccountRecord, []int{11, 1, 12, 12, 12, 10, 10, 10, 12, 12, 10, 10, 178}, []bool{false, false, true, true, true, false, false, false, true, true, false, false, false}, &ws.FdAcctfileRec.FdAcctId, []int{11}, []bool{false}, false, &ws.AcctfileStatus, &cobolIoErr)
        if strings.TrimRight(cobolGroupStr(ws.AcctfileStatus), " ") == strings.TrimRight("00", " ") {
            ws.ApplResult = 0
            ws.ArrArrayRec = ArrArrayRec{}
            para_f1100DisplayAcctRecord()
            if goback { return }
            para_f1300PopulAcctRecord()
            if goback { return }
            para_f1350WriteAcctRecord()
            if goback { return }
            para_f1400PopulArrayRecord()
            if goback { return }
            para_f1450WriteArryRecord()
            if goback { return }
            ws.VbrcRec1 = VbrcRec1{}
            para_f1500PopulVbrcRecord()
            if goback { return }
            para_f1550WriteVb1Record()
            if goback { return }
            para_f1575WriteVb2Record()
            if goback { return }
        } else {
            if strings.TrimRight(cobolGroupStr(ws.AcctfileStatus), " ") == strings.TrimRight("10", " ") {
                ws.ApplResult = 16
            } else {
                ws.ApplResult = 12
            }
        }
        if ((ws.ApplResult == 0)) {
        } else {
            if ((ws.ApplResult == 16)) {
                ws.EndOfFile = "Y"
            } else {
                fmt.Println("ERROR READING ACCOUNT FILE")
                cobolCopyStruct(&ws.AcctfileStatus, &ws.IoStatus)
                para_f9910DisplayIoStatus()
                if goback { return }
                para_f9999AbendProgram()
                if goback { return }
            }
        }
    }
    para_f1100DisplayAcctRecord = func() {
        fmt.Println("ACCT-ID                 :", ws.AccountRecord.AcctId)
        fmt.Println("ACCT-ACTIVE-STATUS      :", ws.AccountRecord.AcctActiveStatus)
        fmt.Println("ACCT-CURR-BAL           :", ws.AccountRecord.AcctCurrBal)
        fmt.Println("ACCT-CREDIT-LIMIT       :", ws.AccountRecord.AcctCreditLimit)
        fmt.Println("ACCT-CASH-CREDIT-LIMIT  :", ws.AccountRecord.AcctCashCreditLimit)
        fmt.Println("ACCT-OPEN-DATE          :", ws.AccountRecord.AcctOpenDate)
        fmt.Println("ACCT-EXPIRAION-DATE     :", ws.AccountRecord.AcctExpiraionDate)
        fmt.Println("ACCT-REISSUE-DATE       :", ws.AccountRecord.AcctReissueDate)
        fmt.Println("ACCT-CURR-CYC-CREDIT    :", ws.AccountRecord.AcctCurrCycCredit)
        fmt.Println("ACCT-CURR-CYC-DEBIT     :", ws.AccountRecord.AcctCurrCycDebit)
        fmt.Println("ACCT-GROUP-ID           :", ws.AccountRecord.AcctGroupId)
        fmt.Println("-------------------------------------------------")
    }
    para_f1300PopulAcctRecord = func() {
        ws.OutAcctRec.OutAcctId = ws.AccountRecord.AcctId
        ws.OutAcctRec.OutAcctActiveStatus = ws.AccountRecord.AcctActiveStatus
        ws.OutAcctRec.OutAcctCurrBal = ws.AccountRecord.AcctCurrBal
        ws.OutAcctRec.OutAcctCreditLimit = ws.AccountRecord.AcctCreditLimit
        ws.OutAcctRec.OutAcctCashCreditLimit = ws.AccountRecord.AcctCashCreditLimit
        ws.OutAcctRec.OutAcctOpenDate = ws.AccountRecord.AcctOpenDate
        ws.OutAcctRec.OutAcctExpiraionDate = ws.AccountRecord.AcctExpiraionDate
        ws.CodatecnRec.CodatecnInRec.CodatecnInpDate = ws.AccountRecord.AcctReissueDate
    }
    para_wsReissueDate = func() {
        ws.CodatecnRec.CodatecnInRec.CodatecnType = "2"
        ws.CodatecnRec.CodatecnOutRec.CodatecnOuttype = "2"
        cobolCall("COBDATFT", &ws.CodatecnRec)
        ws.OutAcctRec.OutAcctReissueDate = ws.CodatecnRec.CodatecnOutRec.Codatecn0utDate
        ws.OutAcctRec.OutAcctCurrCycCredit = ws.AccountRecord.AcctCurrCycCredit
        if ws.AccountRecord.AcctCurrCycDebit == 0 {
            ws.OutAcctRec.OutAcctCurrCycDebit = 252500
        }
        ws.OutAcctRec.OutAcctGroupId = ws.AccountRecord.AcctGroupId
    }
    para_f1350WriteAcctRecord = func() {
        cobolGenWrite("OUT-FILE", &ws.OutAcctRec, []int{11, 1, 12, 12, 12, 10, 10, 10, 12, 12, 10}, []bool{false, false, true, true, true, false, false, false, true, true, false}, false, &ws.OutfileStatus, &cobolIoErr)
        if strings.TrimRight(cobolGroupStr(ws.OutfileStatus), " ") != strings.TrimRight("00", " ") && strings.TrimRight(cobolGroupStr(ws.OutfileStatus), " ") != strings.TrimRight("10", " ") {
            fmt.Println("ACCOUNT FILE WRITE STATUS IS:", ws.OutfileStatus)
            cobolCopyStruct(&ws.OutfileStatus, &ws.IoStatus)
            para_f9910DisplayIoStatus()
            if goback { return }
            para_f9999AbendProgram()
            if goback { return }
        }
    }
    para_f1400PopulArrayRecord = func() {
        ws.ArrArrayRec.ArrAcctId = ws.AccountRecord.AcctId
        ws.ArrArrayRec.ArrAcctBal[cobolIdx(1, len(ws.ArrArrayRec.ArrAcctBal))].ArrAcctCurrBal = ws.AccountRecord.AcctCurrBal
        ws.ArrArrayRec.ArrAcctBal[cobolIdx(1, len(ws.ArrArrayRec.ArrAcctBal))].ArrAcctCurrCycDebit = 100500
        ws.ArrArrayRec.ArrAcctBal[cobolIdx(2, len(ws.ArrArrayRec.ArrAcctBal))].ArrAcctCurrBal = ws.AccountRecord.AcctCurrBal
        ws.ArrArrayRec.ArrAcctBal[cobolIdx(2, len(ws.ArrArrayRec.ArrAcctBal))].ArrAcctCurrCycDebit = 152500
        ws.ArrArrayRec.ArrAcctBal[cobolIdx(3, len(ws.ArrArrayRec.ArrAcctBal))].ArrAcctCurrBal = -102500
        ws.ArrArrayRec.ArrAcctBal[cobolIdx(3, len(ws.ArrArrayRec.ArrAcctBal))].ArrAcctCurrCycDebit = -250000
    }
    para_f1450WriteArryRecord = func() {
        cobolGenWrite("ARRY-FILE", &ws.ArrArrayRec, []int{11, 12, 12, 12, 12, 12, 12, 12, 12, 12, 12, 4}, []bool{false, true, true, true, true, true, true, true, true, true, true, false}, false, &ws.ArryfileStatus, &cobolIoErr)
        if strings.TrimRight(cobolGroupStr(ws.ArryfileStatus), " ") != strings.TrimRight("00", " ") && strings.TrimRight(cobolGroupStr(ws.ArryfileStatus), " ") != strings.TrimRight("10", " ") {
            fmt.Println("ACCOUNT FILE WRITE STATUS IS:", ws.ArryfileStatus)
            cobolCopyStruct(&ws.ArryfileStatus, &ws.IoStatus)
            para_f9910DisplayIoStatus()
            if goback { return }
            para_f9999AbendProgram()
            if goback { return }
        }
    }
    para_f1500PopulVbrcRecord = func() {
        ws.VbrcRec1.Vb1AcctId = ws.AccountRecord.AcctId
    }
    para_vb2AcctId = func() {
        ws.VbrcRec1.Vb1AcctActiveStatus = ws.AccountRecord.AcctActiveStatus
        ws.VbrcRec2.Vb2AcctCurrBal = ws.AccountRecord.AcctCurrBal
        ws.VbrcRec2.Vb2AcctCreditLimit = ws.AccountRecord.AcctCreditLimit
        ws.VbrcRec2.Vb2AcctReissueYyyy = ws.WsAcctReissueDate.WsAcctReissueYyyy
        fmt.Println("VBRC-REC1:", ws.VbrcRec1)
        fmt.Println("VBRC-REC2:", ws.VbrcRec2)
    }
    para_f1550WriteVb1Record = func() {
        ws.WsRecdLen = 12
        cobolSetSubstr(&ws.VbrRec, 1, ws.WsRecdLen, fmt.Sprint(ws.VbrcRec1))
        cobolGenWrite("VBRC-FILE", &ws.VbrRec, []int{80}, []bool{false}, false, &ws.VbrcfileStatus, &cobolIoErr)
        if strings.TrimRight(cobolGroupStr(ws.VbrcfileStatus), " ") != strings.TrimRight("00", " ") && strings.TrimRight(cobolGroupStr(ws.VbrcfileStatus), " ") != strings.TrimRight("10", " ") {
            fmt.Println("ACCOUNT FILE WRITE STATUS IS:", ws.VbrcfileStatus)
            cobolCopyStruct(&ws.VbrcfileStatus, &ws.IoStatus)
            para_f9910DisplayIoStatus()
            if goback { return }
            para_f9999AbendProgram()
            if goback { return }
        }
    }
    para_f1575WriteVb2Record = func() {
        ws.WsRecdLen = 39
        cobolSetSubstr(&ws.VbrRec, 1, ws.WsRecdLen, fmt.Sprint(ws.VbrcRec2))
        cobolGenWrite("VBRC-FILE", &ws.VbrRec, []int{80}, []bool{false}, false, &ws.VbrcfileStatus, &cobolIoErr)
        if strings.TrimRight(cobolGroupStr(ws.VbrcfileStatus), " ") != strings.TrimRight("00", " ") && strings.TrimRight(cobolGroupStr(ws.VbrcfileStatus), " ") != strings.TrimRight("10", " ") {
            fmt.Println("ACCOUNT FILE WRITE STATUS IS:", ws.VbrcfileStatus)
            cobolCopyStruct(&ws.VbrcfileStatus, &ws.IoStatus)
            para_f9910DisplayIoStatus()
            if goback { return }
            para_f9999AbendProgram()
            if goback { return }
        }
    }
    para_f0000AcctfileOpen = func() {
        ws.ApplResult = 8
        cobolGenOpen("ACCTFILE-FILE", "ACCTFILE", "INPUT", true, false, 0, 11, 0, 0, &ws.AcctfileStatus)
        if strings.TrimRight(cobolGroupStr(ws.AcctfileStatus), " ") == strings.TrimRight("00", " ") {
            ws.ApplResult = 0
        } else {
            ws.ApplResult = 12
        }
        if ((ws.ApplResult == 0)) {
        } else {
            fmt.Println("ERROR OPENING ACCTFILE")
            cobolCopyStruct(&ws.AcctfileStatus, &ws.IoStatus)
            para_f9910DisplayIoStatus()
            if goback { return }
            para_f9999AbendProgram()
            if goback { return }
        }
    }
    para_f2000OutfileOpen = func() {
        ws.ApplResult = 8
        cobolGenOpen("OUT-FILE", "OUTFILE", "OUTPUT", false, false, 0, 0, 0, 0, &ws.OutfileStatus)
        if strings.TrimRight(cobolGroupStr(ws.OutfileStatus), " ") == strings.TrimRight("00", " ") {
            ws.ApplResult = 0
        } else {
            ws.ApplResult = 12
        }
        if ((ws.ApplResult == 0)) {
        } else {
            fmt.Println("ERROR OPENING OUTFILE", ws.OutfileStatus)
            cobolCopyStruct(&ws.OutfileStatus, &ws.IoStatus)
            para_f9910DisplayIoStatus()
            if goback { return }
            para_f9999AbendProgram()
            if goback { return }
        }
    }
    para_f3000ArrfileOpen = func() {
        ws.ApplResult = 8
        cobolGenOpen("ARRY-FILE", "ARRYFILE", "OUTPUT", false, false, 0, 0, 0, 0, &ws.ArryfileStatus)
        if strings.TrimRight(cobolGroupStr(ws.ArryfileStatus), " ") == strings.TrimRight("00", " ") {
            ws.ApplResult = 0
        } else {
            ws.ApplResult = 12
        }
        if ((ws.ApplResult == 0)) {
        } else {
            fmt.Println("ERROR OPENING ARRAYFILE", ws.ArryfileStatus)
            cobolCopyStruct(&ws.ArryfileStatus, &ws.IoStatus)
            para_f9910DisplayIoStatus()
            if goback { return }
            para_f9999AbendProgram()
            if goback { return }
        }
    }
    para_f4000VbrfileOpen = func() {
        ws.ApplResult = 8
        cobolGenOpen("VBRC-FILE", "VBRCFILE", "OUTPUT", false, false, 0, 0, 0, 0, &ws.VbrcfileStatus)
        if strings.TrimRight(cobolGroupStr(ws.VbrcfileStatus), " ") == strings.TrimRight("00", " ") {
            ws.ApplResult = 0
        } else {
            ws.ApplResult = 12
        }
        if ((ws.ApplResult == 0)) {
        } else {
            fmt.Println("ERROR OPENING VBRC FILE", ws.VbrcfileStatus)
            cobolCopyStruct(&ws.VbrcfileStatus, &ws.IoStatus)
            para_f9910DisplayIoStatus()
            if goback { return }
            para_f9999AbendProgram()
            if goback { return }
        }
    }
    para_f9000AcctfileClose = func() {
        cAssignInt(&ws.ApplResult, cToInt(cRatAdd(cRatLit("8"), cRatLit("0")), 0, false, 999999999, &cobolSizeErr), 999999999, &cobolSizeErr)
        cobolGenClose("ACCTFILE-FILE", &ws.AcctfileStatus)
        if strings.TrimRight(cobolGroupStr(ws.AcctfileStatus), " ") == strings.TrimRight("00", " ") {
            ws.ApplResult = cToInt(cRatSub(cRat(ws.ApplResult, 0), cRat(ws.ApplResult, 0)), 0, false, 999999999, &cobolSizeErr)
        } else {
            cAssignInt(&ws.ApplResult, cToInt(cRatAdd(cRatLit("12"), cRatLit("0")), 0, false, 999999999, &cobolSizeErr), 999999999, &cobolSizeErr)
        }
        if ((ws.ApplResult == 0)) {
        } else {
            fmt.Println("ERROR CLOSING ACCOUNT FILE")
            cobolCopyStruct(&ws.AcctfileStatus, &ws.IoStatus)
            para_f9910DisplayIoStatus()
            if goback { return }
            para_f9999AbendProgram()
            if goback { return }
        }
    }
    para_f9999AbendProgram = func() {
        fmt.Println("ABENDING PROGRAM")
        ws.Timing = 0
        ws.Abcode = 999
        cobolCall("CEE3ABD", nil, &ws.Timing)
    }
    para_f9910DisplayIoStatus = func() {
        if !cobolIsNumeric(ws.IoStatus) || strings.TrimRight(ws.IoStatus.IoStat1, " ") == strings.TrimRight("9", " ") {
            cobolSetSubstr(&ws.IoStatus04, 1, 1, fmt.Sprint(ws.IoStatus.IoStat1))
            ws.TwoBytesBinary = 0
            ws.TwoBytesAlpha.TwoBytesRight = ws.IoStatus.IoStat2
            ws.IoStatus04.IoStatus0403 = ws.TwoBytesBinary
            fmt.Println("FILE STATUS IS: NNNN", ws.IoStatus04)
        } else {
            cobolSetSubstr(&ws.IoStatus04, 3, 2, fmt.Sprint(ws.IoStatus))
            fmt.Println("FILE STATUS IS: NNNN", ws.IoStatus04)
        }
    }
    fmt.Println("START OF EXECUTION OF PROGRAM CBACT01C")
    para_f0000AcctfileOpen()
    if goback { return }
    para_f2000OutfileOpen()
    if goback { return }
    para_f3000ArrfileOpen()
    if goback { return }
    para_f4000VbrfileOpen()
    if goback { return }
    for !(strings.TrimRight(ws.EndOfFile, " ") == strings.TrimRight("Y", " ")) {
        if strings.TrimRight(ws.EndOfFile, " ") == strings.TrimRight("N", " ") {
            para_f1000AcctfileGetNext()
            if goback { return }
            if strings.TrimRight(ws.EndOfFile, " ") == strings.TrimRight("N", " ") {
                fmt.Println(ws.AccountRecord)
            }
        }
    }
    para_f9000AcctfileClose()
    if goback { return }
    fmt.Println("END OF EXECUTION OF PROGRAM CBACT01C")
    goback = true; return
}

func main() {

    Executar_Cbact01c()
    fmt.Println("[CERTIFICADO GO] CBACT01C OK")
}