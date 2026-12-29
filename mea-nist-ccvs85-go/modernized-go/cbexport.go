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
    CustomerRecord CustomerRecord
    AccountRecord AccountRecord
    CardXrefRecord CardXrefRecord
    TranRecord TranRecord
    CardRecord CardRecord
    ExportOutputRecord string
    ExportRecord ExportRecord
    WsFileStatusArea WsFileStatusArea
    WsExportControl WsExportControl
    WsTimestampFields WsTimestampFields
    WsExportStatistics WsExportStatistics
}

type CustomerRecord struct {
    CustId int64
    CustFirstName string
    CustMiddleName string
    CustLastName string
    CustAddrLine1 string
    CustAddrLine2 string
    CustAddrLine3 string
    CustAddrStateCd string
    CustAddrCountryCd string
    CustAddrZip string
    CustPhoneNum1 string
    CustPhoneNum2 string
    CustSsn int64
    CustGovtIssuedId string
    CustDobYyyyMmDd string
    CustEftAccountId string
    CustPriCardHolderInd string
    CustFicoCreditScore int64
    Filler6 string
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
    Filler7 string
}

type CardXrefRecord struct {
    XrefCardNum string
    XrefCustId int64
    XrefAcctId int64
    Filler8 string
}

type TranRecord struct {
    TranId string
    TranTypeCd string
    TranCatCd int64
    TranSource string
    TranDesc string
    TranAmt int64
    TranMerchantId int64
    TranMerchantName string
    TranMerchantCity string
    TranMerchantZip string
    TranCardNum string
    TranOrigTs string
    TranProcTs string
    Filler9 string
}

type CardRecord struct {
    CardNum string
    CardAcctId int64
    CardCvvCd int64
    CardEmbossedName string
    CardExpiraionDate string
    CardActiveStatus string
    Filler10 string
}

type ExportRecord_ExportTimestampR struct {
    ExportDate string
    ExportDateTimeSep string
    ExportTime string
}

type ExportRecord_ExportCustomerData_ExpCustAddrLines struct {
    ExpCustAddrLine string
}

type ExportRecord_ExportCustomerData_ExpCustPhoneNums struct {
    ExpCustPhoneNum string
}

type ExportRecord_ExportCustomerData struct {
    ExpCustId int64
    ExpCustFirstName string
    ExpCustMiddleName string
    ExpCustLastName string
    ExpCustAddrLines [3]ExportRecord_ExportCustomerData_ExpCustAddrLines
    ExpCustAddrStateCd string
    ExpCustAddrCountryCd string
    ExpCustAddrZip string
    ExpCustPhoneNums [2]ExportRecord_ExportCustomerData_ExpCustPhoneNums
    ExpCustSsn int64
    ExpCustGovtIssuedId string
    ExpCustDobYyyyMmDd string
    ExpCustEftAccountId string
    ExpCustPriCardHolderInd string
    ExpCustFicoCreditScore int64
    Filler11 string
}

type ExportRecord_ExportAccountData struct {
    ExpAcctId int64
    ExpAcctActiveStatus string
    ExpAcctCurrBal int64
    ExpAcctCreditLimit int64
    ExpAcctCashCreditLimit int64
    ExpAcctOpenDate string
    ExpAcctExpiraionDate string
    ExpAcctReissueDate string
    ExpAcctCurrCycCredit int64
    ExpAcctCurrCycDebit int64
    ExpAcctAddrZip string
    ExpAcctGroupId string
    Filler12 string
}

type ExportRecord_ExportTransactionData struct {
    ExpTranId string
    ExpTranTypeCd string
    ExpTranCatCd int64
    ExpTranSource string
    ExpTranDesc string
    ExpTranAmt int64
    ExpTranMerchantId int64
    ExpTranMerchantName string
    ExpTranMerchantCity string
    ExpTranMerchantZip string
    ExpTranCardNum string
    ExpTranOrigTs string
    ExpTranProcTs string
    Filler13 string
}

type ExportRecord_ExportCardXrefData struct {
    ExpXrefCardNum string
    ExpXrefCustId int64
    ExpXrefAcctId int64
    Filler14 string
}

type ExportRecord_ExportCardData struct {
    ExpCardNum string
    ExpCardAcctId int64
    ExpCardCvvCd int64
    ExpCardEmbossedName string
    ExpCardExpiraionDate string
    ExpCardActiveStatus string
    Filler15 string
}

type ExportRecord struct {
    ExportRecType string
    ExportTimestamp string
    ExportTimestampR ExportRecord_ExportTimestampR
    ExportSequenceNum int64
    ExportBranchId string
    ExportRegionCode string
    ExportRecordData string
    ExportCustomerData ExportRecord_ExportCustomerData
    ExportAccountData ExportRecord_ExportAccountData
    ExportTransactionData ExportRecord_ExportTransactionData
    ExportCardXrefData ExportRecord_ExportCardXrefData
    ExportCardData ExportRecord_ExportCardData
}

type WsFileStatusArea struct {
    WsCustomerStatus string
    WsAccountStatus string
    WsXrefStatus string
    WsTransactionStatus string
    WsCardStatus string
    WsExportStatus string
}

type WsExportControl struct {
    WsExportDate string
    WsExportTime string
    WsFormattedTimestamp string
    WsSequenceCounter int64
}

type WsTimestampFields_WsCurrentDate struct {
    WsCurrYear int64
    WsCurrMonth int64
    WsCurrDay int64
}

type WsTimestampFields_WsCurrentTime struct {
    WsCurrHour int64
    WsCurrMinute int64
    WsCurrSecond int64
    WsCurrHundredth int64
}

type WsTimestampFields struct {
    WsCurrentDate WsTimestampFields_WsCurrentDate
    WsCurrentTime WsTimestampFields_WsCurrentTime
}

type WsExportStatistics struct {
    WsCustomerRecordsExported int64
    WsAccountRecordsExported int64
    WsXrefRecordsExported int64
    WsTranRecordsExported int64
    WsCardRecordsExported int64
    WsTotalRecordsExported int64
}


func Executar_Cbexport() {
    var ws WorkingStorage
    ws.WsExportControl.WsSequenceCounter = 0
    ws.WsExportStatistics.WsCustomerRecordsExported = 0
    ws.WsExportStatistics.WsAccountRecordsExported = 0
    ws.WsExportStatistics.WsXrefRecordsExported = 0
    ws.WsExportStatistics.WsTranRecordsExported = 0
    ws.WsExportStatistics.WsCardRecordsExported = 0
    ws.WsExportStatistics.WsTotalRecordsExported = 0
    _ = ws
    var returnCode int64; _ = returnCode

    goback := false; _ = goback
    cobolSizeErr := false; _ = cobolSizeErr
    cobolIoErr := false; _ = cobolIoErr
    var para_f0000MainProcessing, para_f1000Initialize, para_f1050GenerateTimestamp, para_f1100OpenFiles, para_f2000ExportCustomers, para_wsCustomerRecordsExported, para_f2100ReadCustomerRecord, para_f2200CreateCustomerExpRec, para_f3000ExportAccounts, para_wsAccountRecordsExported, para_f3100ReadAccountRecord, para_f3200CreateAccountExpRec, para_f4000ExportXrefs, para_wsXrefRecordsExported, para_f4100ReadXrefRecord, para_f4200CreateXrefExportRecord, para_f5000ExportTransactions, para_wsTranRecordsExported, para_f5100ReadTransactionRecord, para_f5200CreateTranExpRec, para_f5500ExportCards, para_wsCardRecordsExported, para_f5600ReadCardRecord, para_f5700CreateCardExportRecord, para_f6000Finalize, para_wsTotalRecordsExported, para_f9999AbendProgram func()
    _ = para_f0000MainProcessing
    _ = para_f1000Initialize
    _ = para_f1050GenerateTimestamp
    _ = para_f1100OpenFiles
    _ = para_f2000ExportCustomers
    _ = para_wsCustomerRecordsExported
    _ = para_f2100ReadCustomerRecord
    _ = para_f2200CreateCustomerExpRec
    _ = para_f3000ExportAccounts
    _ = para_wsAccountRecordsExported
    _ = para_f3100ReadAccountRecord
    _ = para_f3200CreateAccountExpRec
    _ = para_f4000ExportXrefs
    _ = para_wsXrefRecordsExported
    _ = para_f4100ReadXrefRecord
    _ = para_f4200CreateXrefExportRecord
    _ = para_f5000ExportTransactions
    _ = para_wsTranRecordsExported
    _ = para_f5100ReadTransactionRecord
    _ = para_f5200CreateTranExpRec
    _ = para_f5500ExportCards
    _ = para_wsCardRecordsExported
    _ = para_f5600ReadCardRecord
    _ = para_f5700CreateCardExportRecord
    _ = para_f6000Finalize
    _ = para_wsTotalRecordsExported
    _ = para_f9999AbendProgram
    para_f0000MainProcessing = func() {
        para_f1000Initialize()
        if goback { return }
        para_f2000ExportCustomers()
        if goback { return }
        para_f3000ExportAccounts()
        if goback { return }
        para_f4000ExportXrefs()
        if goback { return }
        para_f5000ExportTransactions()
        if goback { return }
        para_f5500ExportCards()
        if goback { return }
        para_f6000Finalize()
        if goback { return }
        goback = true; return
    }
    para_f1000Initialize = func() {
        fmt.Println("CBEXPORT: Starting Customer Data Export")
        para_f1050GenerateTimestamp()
        if goback { return }
        para_f1100OpenFiles()
        if goback { return }
        fmt.Println("CBEXPORT: Export Date: ", ws.WsExportControl.WsExportDate)
        fmt.Println("CBEXPORT: Export Time: ", ws.WsExportControl.WsExportTime)
    }
    para_f1050GenerateTimestamp = func() {
        cobolUnpackFixed(time.Now().Format("20060102"), &ws.WsTimestampFields.WsCurrentDate, []int{4, 2, 2}, []bool{false, false, false})
        cobolUnpackFixed(time.Now().Format("15040500"), &ws.WsTimestampFields.WsCurrentTime, []int{2, 2, 2, 2}, []bool{false, false, false, false})
        ws.WsExportControl.WsExportDate = fmt.Sprintf("%04d", ws.WsTimestampFields.WsCurrentDate.WsCurrYear) + "-" + fmt.Sprintf("%02d", ws.WsTimestampFields.WsCurrentDate.WsCurrMonth) + "-" + fmt.Sprintf("%02d", ws.WsTimestampFields.WsCurrentDate.WsCurrDay)
        ws.WsExportControl.WsExportTime = fmt.Sprintf("%02d", ws.WsTimestampFields.WsCurrentTime.WsCurrHour) + ":" + fmt.Sprintf("%02d", ws.WsTimestampFields.WsCurrentTime.WsCurrMinute) + ":" + fmt.Sprintf("%02d", ws.WsTimestampFields.WsCurrentTime.WsCurrSecond)
        ws.WsExportControl.WsFormattedTimestamp = ws.WsExportControl.WsExportDate + " " + ws.WsExportControl.WsExportTime + ".00"
    }
    para_f1100OpenFiles = func() {
        cobolGenOpen("CUSTOMER-INPUT", "CUSTFILE", "INPUT", true, false, 0, 9, 0, 0, &ws.WsFileStatusArea.WsCustomerStatus)
        if !(((ws.WsFileStatusArea.WsCustomerStatus == "00"))) {
            fmt.Println("ERROR: Cannot open CUSTOMER-INPUT, Status: ", ws.WsFileStatusArea.WsCustomerStatus)
            para_f9999AbendProgram()
            if goback { return }
        }
        cobolGenOpen("ACCOUNT-INPUT", "ACCTFILE", "INPUT", true, false, 0, 11, 0, 0, &ws.WsFileStatusArea.WsAccountStatus)
        if !(((ws.WsFileStatusArea.WsAccountStatus == "00"))) {
            fmt.Println("ERROR: Cannot open ACCOUNT-INPUT, Status: ", ws.WsFileStatusArea.WsAccountStatus)
            para_f9999AbendProgram()
            if goback { return }
        }
        cobolGenOpen("XREF-INPUT", "XREFFILE", "INPUT", true, false, 0, 16, 0, 0, &ws.WsFileStatusArea.WsXrefStatus)
        if !(((ws.WsFileStatusArea.WsXrefStatus == "00"))) {
            fmt.Println("ERROR: Cannot open XREF-INPUT, Status: ", ws.WsFileStatusArea.WsXrefStatus)
            para_f9999AbendProgram()
            if goback { return }
        }
        cobolGenOpen("TRANSACTION-INPUT", "TRANSACT", "INPUT", true, false, 0, 16, 0, 0, &ws.WsFileStatusArea.WsTransactionStatus)
        if !(((ws.WsFileStatusArea.WsTransactionStatus == "00"))) {
            fmt.Println("ERROR: Cannot open TRANSACTION-INPUT, Status: ", ws.WsFileStatusArea.WsTransactionStatus)
            para_f9999AbendProgram()
            if goback { return }
        }
        cobolGenOpen("CARD-INPUT", "CARDFILE", "INPUT", true, false, 0, 16, 0, 0, &ws.WsFileStatusArea.WsCardStatus)
        if !(((ws.WsFileStatusArea.WsCardStatus == "00"))) {
            fmt.Println("ERROR: Cannot open CARD-INPUT, Status: ", ws.WsFileStatusArea.WsCardStatus)
            para_f9999AbendProgram()
            if goback { return }
        }
        cobolGenOpen("EXPORT-OUTPUT", "EXPFILE", "OUTPUT", true, false, 0, 0, 0, 0, &ws.WsFileStatusArea.WsExportStatus)
        if !(((ws.WsFileStatusArea.WsExportStatus == "00"))) {
            fmt.Println("ERROR: Cannot open EXPORT-OUTPUT, Status: ", ws.WsFileStatusArea.WsExportStatus)
            para_f9999AbendProgram()
            if goback { return }
        }
    }
    para_f2000ExportCustomers = func() {
        fmt.Println("CBEXPORT: Processing customer records")
        para_f2100ReadCustomerRecord()
        if goback { return }
        for !(((ws.WsFileStatusArea.WsCustomerStatus == "10"))) {
            para_f2200CreateCustomerExpRec()
            if goback { return }
            para_f2100ReadCustomerRecord()
            if goback { return }
        }
        fmt.Println("CBEXPORT: Customers exported: ")
    }
    para_wsCustomerRecordsExported = func() {
    }
    para_f2100ReadCustomerRecord = func() {
        cobolGenRead("CUSTOMER-INPUT", &ws.CustomerRecord, []int{9, 25, 25, 25, 50, 50, 50, 2, 3, 10, 15, 15, 9, 20, 10, 10, 1, 3, 168}, []bool{false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false}, &ws.CustomerRecord.CustId, []int{9}, []bool{false}, false, &ws.WsFileStatusArea.WsCustomerStatus, &cobolIoErr)
        if !(((ws.WsFileStatusArea.WsCustomerStatus == "00"))) && !(((ws.WsFileStatusArea.WsCustomerStatus == "10"))) {
            fmt.Println("ERROR: Reading CUSTOMER-INPUT, Status: ", ws.WsFileStatusArea.WsCustomerStatus)
            para_f9999AbendProgram()
            if goback { return }
        }
    }
    para_f2200CreateCustomerExpRec = func() {
        ws.ExportRecord = ExportRecord{}
        ws.ExportRecord.ExportRecType = "C"
        ws.ExportRecord.ExportTimestamp = ws.WsExportControl.WsFormattedTimestamp
        ws.WsExportControl.WsSequenceCounter = cToInt(cRatAdd(cRat(ws.WsExportControl.WsSequenceCounter, 0), cRatLit("1")), 0, false, 999999999, &cobolSizeErr)
        ws.ExportRecord.ExportSequenceNum = ws.WsExportControl.WsSequenceCounter
        ws.ExportRecord.ExportBranchId = "0001"
        ws.ExportRecord.ExportRegionCode = "NORTH"
        ws.ExportRecord.ExportCustomerData.ExpCustId = ws.CustomerRecord.CustId
        ws.ExportRecord.ExportCustomerData.ExpCustFirstName = ws.CustomerRecord.CustFirstName
        ws.ExportRecord.ExportCustomerData.ExpCustMiddleName = ws.CustomerRecord.CustMiddleName
        ws.ExportRecord.ExportCustomerData.ExpCustLastName = ws.CustomerRecord.CustLastName
        ws.ExportRecord.ExportCustomerData.ExpCustAddrLines[cobolIdx(1, len(ws.ExportRecord.ExportCustomerData.ExpCustAddrLines))].ExpCustAddrLine = ws.CustomerRecord.CustAddrLine1
        ws.ExportRecord.ExportCustomerData.ExpCustAddrLines[cobolIdx(2, len(ws.ExportRecord.ExportCustomerData.ExpCustAddrLines))].ExpCustAddrLine = ws.CustomerRecord.CustAddrLine2
        ws.ExportRecord.ExportCustomerData.ExpCustAddrLines[cobolIdx(3, len(ws.ExportRecord.ExportCustomerData.ExpCustAddrLines))].ExpCustAddrLine = ws.CustomerRecord.CustAddrLine3
        ws.ExportRecord.ExportCustomerData.ExpCustAddrStateCd = ws.CustomerRecord.CustAddrStateCd
        ws.ExportRecord.ExportCustomerData.ExpCustAddrCountryCd = ws.CustomerRecord.CustAddrCountryCd
        ws.ExportRecord.ExportCustomerData.ExpCustAddrZip = ws.CustomerRecord.CustAddrZip
        ws.ExportRecord.ExportCustomerData.ExpCustPhoneNums[cobolIdx(1, len(ws.ExportRecord.ExportCustomerData.ExpCustPhoneNums))].ExpCustPhoneNum = ws.CustomerRecord.CustPhoneNum1
        ws.ExportRecord.ExportCustomerData.ExpCustPhoneNums[cobolIdx(2, len(ws.ExportRecord.ExportCustomerData.ExpCustPhoneNums))].ExpCustPhoneNum = ws.CustomerRecord.CustPhoneNum2
        ws.ExportRecord.ExportCustomerData.ExpCustSsn = ws.CustomerRecord.CustSsn
        ws.ExportRecord.ExportCustomerData.ExpCustGovtIssuedId = ws.CustomerRecord.CustGovtIssuedId
        ws.ExportRecord.ExportCustomerData.ExpCustDobYyyyMmDd = ws.CustomerRecord.CustDobYyyyMmDd
        ws.ExportRecord.ExportCustomerData.ExpCustEftAccountId = ws.CustomerRecord.CustEftAccountId
        ws.ExportRecord.ExportCustomerData.ExpCustPriCardHolderInd = ws.CustomerRecord.CustPriCardHolderInd
        ws.ExportRecord.ExportCustomerData.ExpCustFicoCreditScore = ws.CustomerRecord.CustFicoCreditScore
        cobolGenWrite("EXPORT-OUTPUT", &ws.ExportRecord, []int{1, 26, 10, 1, 15, 9, 4, 5, 460, 9, 25, 25, 25, 50, 50, 50, 2, 3, 10, 15, 15, 9, 20, 10, 10, 1, 3, 134, 11, 1, 12, 12, 12, 10, 10, 10, 12, 12, 10, 10, 352, 16, 2, 4, 10, 100, 11, 9, 50, 50, 10, 16, 26, 26, 140, 16, 9, 11, 427, 16, 11, 3, 50, 10, 1, 373}, []bool{false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, true, true, true, false, false, false, true, true, false, false, false, false, false, false, false, false, true, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false}, false, &ws.WsFileStatusArea.WsExportStatus, &cobolIoErr)
        if !(((ws.WsFileStatusArea.WsExportStatus == "00"))) {
            fmt.Println("ERROR: Writing export record, Status: ", ws.WsFileStatusArea.WsExportStatus)
            para_f9999AbendProgram()
            if goback { return }
        }
        ws.WsExportStatistics.WsCustomerRecordsExported = cToInt(cRatAdd(cRat(ws.WsExportStatistics.WsCustomerRecordsExported, 0), cRatLit("1")), 0, false, 999999999, &cobolSizeErr)
        ws.WsExportStatistics.WsTotalRecordsExported = cToInt(cRatAdd(cRat(ws.WsExportStatistics.WsTotalRecordsExported, 0), cRatLit("1")), 0, false, 999999999, &cobolSizeErr)
    }
    para_f3000ExportAccounts = func() {
        fmt.Println("CBEXPORT: Processing account records")
        para_f3100ReadAccountRecord()
        if goback { return }
        for !(((ws.WsFileStatusArea.WsAccountStatus == "10"))) {
            para_f3200CreateAccountExpRec()
            if goback { return }
            para_f3100ReadAccountRecord()
            if goback { return }
        }
        fmt.Println("CBEXPORT: Accounts exported: ")
    }
    para_wsAccountRecordsExported = func() {
    }
    para_f3100ReadAccountRecord = func() {
        cobolGenRead("ACCOUNT-INPUT", &ws.AccountRecord, []int{11, 1, 12, 12, 12, 10, 10, 10, 12, 12, 10, 10, 178}, []bool{false, false, true, true, true, false, false, false, true, true, false, false, false}, &ws.AccountRecord.AcctId, []int{11}, []bool{false}, false, &ws.WsFileStatusArea.WsAccountStatus, &cobolIoErr)
        if !(((ws.WsFileStatusArea.WsAccountStatus == "00"))) && !(((ws.WsFileStatusArea.WsAccountStatus == "10"))) {
            fmt.Println("ERROR: Reading ACCOUNT-INPUT, Status: ", ws.WsFileStatusArea.WsAccountStatus)
            para_f9999AbendProgram()
            if goback { return }
        }
    }
    para_f3200CreateAccountExpRec = func() {
        ws.ExportRecord = ExportRecord{}
        ws.ExportRecord.ExportRecType = "A"
        ws.ExportRecord.ExportTimestamp = ws.WsExportControl.WsFormattedTimestamp
        ws.WsExportControl.WsSequenceCounter = cToInt(cRatAdd(cRat(ws.WsExportControl.WsSequenceCounter, 0), cRatLit("1")), 0, false, 999999999, &cobolSizeErr)
        ws.ExportRecord.ExportSequenceNum = ws.WsExportControl.WsSequenceCounter
        ws.ExportRecord.ExportBranchId = "0001"
        ws.ExportRecord.ExportRegionCode = "NORTH"
        ws.ExportRecord.ExportAccountData.ExpAcctId = ws.AccountRecord.AcctId
        ws.ExportRecord.ExportAccountData.ExpAcctActiveStatus = ws.AccountRecord.AcctActiveStatus
        ws.ExportRecord.ExportAccountData.ExpAcctCurrBal = ws.AccountRecord.AcctCurrBal
        ws.ExportRecord.ExportAccountData.ExpAcctCreditLimit = ws.AccountRecord.AcctCreditLimit
        ws.ExportRecord.ExportAccountData.ExpAcctCashCreditLimit = ws.AccountRecord.AcctCashCreditLimit
        ws.ExportRecord.ExportAccountData.ExpAcctOpenDate = ws.AccountRecord.AcctOpenDate
        ws.ExportRecord.ExportAccountData.ExpAcctExpiraionDate = ws.AccountRecord.AcctExpiraionDate
        ws.ExportRecord.ExportAccountData.ExpAcctReissueDate = ws.AccountRecord.AcctReissueDate
        ws.ExportRecord.ExportAccountData.ExpAcctCurrCycCredit = ws.AccountRecord.AcctCurrCycCredit
        ws.ExportRecord.ExportAccountData.ExpAcctCurrCycDebit = ws.AccountRecord.AcctCurrCycDebit
        ws.ExportRecord.ExportAccountData.ExpAcctAddrZip = ws.AccountRecord.AcctAddrZip
        ws.ExportRecord.ExportAccountData.ExpAcctGroupId = ws.AccountRecord.AcctGroupId
        cobolGenWrite("EXPORT-OUTPUT", &ws.ExportRecord, []int{1, 26, 10, 1, 15, 9, 4, 5, 460, 9, 25, 25, 25, 50, 50, 50, 2, 3, 10, 15, 15, 9, 20, 10, 10, 1, 3, 134, 11, 1, 12, 12, 12, 10, 10, 10, 12, 12, 10, 10, 352, 16, 2, 4, 10, 100, 11, 9, 50, 50, 10, 16, 26, 26, 140, 16, 9, 11, 427, 16, 11, 3, 50, 10, 1, 373}, []bool{false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, true, true, true, false, false, false, true, true, false, false, false, false, false, false, false, false, true, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false}, false, &ws.WsFileStatusArea.WsExportStatus, &cobolIoErr)
        if !(((ws.WsFileStatusArea.WsExportStatus == "00"))) {
            fmt.Println("ERROR: Writing export record, Status: ", ws.WsFileStatusArea.WsExportStatus)
            para_f9999AbendProgram()
            if goback { return }
        }
        ws.WsExportStatistics.WsAccountRecordsExported = cToInt(cRatAdd(cRat(ws.WsExportStatistics.WsAccountRecordsExported, 0), cRatLit("1")), 0, false, 999999999, &cobolSizeErr)
        ws.WsExportStatistics.WsTotalRecordsExported = cToInt(cRatAdd(cRat(ws.WsExportStatistics.WsTotalRecordsExported, 0), cRatLit("1")), 0, false, 999999999, &cobolSizeErr)
    }
    para_f4000ExportXrefs = func() {
        fmt.Println("CBEXPORT: Processing cross-reference records")
        para_f4100ReadXrefRecord()
        if goback { return }
        for !(((ws.WsFileStatusArea.WsXrefStatus == "10"))) {
            para_f4200CreateXrefExportRecord()
            if goback { return }
            para_f4100ReadXrefRecord()
            if goback { return }
        }
        fmt.Println("CBEXPORT: Cross-references exported: ")
    }
    para_wsXrefRecordsExported = func() {
    }
    para_f4100ReadXrefRecord = func() {
        cobolGenRead("XREF-INPUT", &ws.CardXrefRecord, []int{16, 9, 11, 14}, []bool{false, false, false, false}, &ws.CardXrefRecord.XrefCardNum, []int{16}, []bool{false}, false, &ws.WsFileStatusArea.WsXrefStatus, &cobolIoErr)
        if !(((ws.WsFileStatusArea.WsXrefStatus == "00"))) && !(((ws.WsFileStatusArea.WsXrefStatus == "10"))) {
            fmt.Println("ERROR: Reading XREF-INPUT, Status: ", ws.WsFileStatusArea.WsXrefStatus)
            para_f9999AbendProgram()
            if goback { return }
        }
    }
    para_f4200CreateXrefExportRecord = func() {
        ws.ExportRecord = ExportRecord{}
        ws.ExportRecord.ExportRecType = "X"
        ws.ExportRecord.ExportTimestamp = ws.WsExportControl.WsFormattedTimestamp
        ws.WsExportControl.WsSequenceCounter = cToInt(cRatAdd(cRat(ws.WsExportControl.WsSequenceCounter, 0), cRatLit("1")), 0, false, 999999999, &cobolSizeErr)
        ws.ExportRecord.ExportSequenceNum = ws.WsExportControl.WsSequenceCounter
        ws.ExportRecord.ExportBranchId = "0001"
        ws.ExportRecord.ExportRegionCode = "NORTH"
        ws.ExportRecord.ExportCardXrefData.ExpXrefCardNum = ws.CardXrefRecord.XrefCardNum
        ws.ExportRecord.ExportCardXrefData.ExpXrefCustId = ws.CardXrefRecord.XrefCustId
        ws.ExportRecord.ExportCardXrefData.ExpXrefAcctId = ws.CardXrefRecord.XrefAcctId
        cobolGenWrite("EXPORT-OUTPUT", &ws.ExportRecord, []int{1, 26, 10, 1, 15, 9, 4, 5, 460, 9, 25, 25, 25, 50, 50, 50, 2, 3, 10, 15, 15, 9, 20, 10, 10, 1, 3, 134, 11, 1, 12, 12, 12, 10, 10, 10, 12, 12, 10, 10, 352, 16, 2, 4, 10, 100, 11, 9, 50, 50, 10, 16, 26, 26, 140, 16, 9, 11, 427, 16, 11, 3, 50, 10, 1, 373}, []bool{false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, true, true, true, false, false, false, true, true, false, false, false, false, false, false, false, false, true, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false}, false, &ws.WsFileStatusArea.WsExportStatus, &cobolIoErr)
        if !(((ws.WsFileStatusArea.WsExportStatus == "00"))) {
            fmt.Println("ERROR: Writing export record, Status: ", ws.WsFileStatusArea.WsExportStatus)
            para_f9999AbendProgram()
            if goback { return }
        }
        ws.WsExportStatistics.WsXrefRecordsExported = cToInt(cRatAdd(cRat(ws.WsExportStatistics.WsXrefRecordsExported, 0), cRatLit("1")), 0, false, 999999999, &cobolSizeErr)
        ws.WsExportStatistics.WsTotalRecordsExported = cToInt(cRatAdd(cRat(ws.WsExportStatistics.WsTotalRecordsExported, 0), cRatLit("1")), 0, false, 999999999, &cobolSizeErr)
    }
    para_f5000ExportTransactions = func() {
        fmt.Println("CBEXPORT: Processing transaction records")
        para_f5100ReadTransactionRecord()
        if goback { return }
        for !(((ws.WsFileStatusArea.WsTransactionStatus == "10"))) {
            para_f5200CreateTranExpRec()
            if goback { return }
            para_f5100ReadTransactionRecord()
            if goback { return }
        }
        fmt.Println("CBEXPORT: Transactions exported: ")
    }
    para_wsTranRecordsExported = func() {
    }
    para_f5100ReadTransactionRecord = func() {
        cobolGenRead("TRANSACTION-INPUT", &ws.TranRecord, []int{16, 2, 4, 10, 100, 11, 9, 50, 50, 10, 16, 26, 26, 20}, []bool{false, false, false, false, false, true, false, false, false, false, false, false, false, false}, &ws.TranRecord.TranId, []int{16}, []bool{false}, false, &ws.WsFileStatusArea.WsTransactionStatus, &cobolIoErr)
        if !(((ws.WsFileStatusArea.WsTransactionStatus == "00"))) && !(((ws.WsFileStatusArea.WsTransactionStatus == "10"))) {
            fmt.Println("ERROR: Reading TRANSACTION-INPUT, Status: ", ws.WsFileStatusArea.WsTransactionStatus)
            para_f9999AbendProgram()
            if goback { return }
        }
    }
    para_f5200CreateTranExpRec = func() {
        ws.ExportRecord = ExportRecord{}
        ws.ExportRecord.ExportRecType = "T"
        ws.ExportRecord.ExportTimestamp = ws.WsExportControl.WsFormattedTimestamp
        ws.WsExportControl.WsSequenceCounter = cToInt(cRatAdd(cRat(ws.WsExportControl.WsSequenceCounter, 0), cRatLit("1")), 0, false, 999999999, &cobolSizeErr)
        ws.ExportRecord.ExportSequenceNum = ws.WsExportControl.WsSequenceCounter
        ws.ExportRecord.ExportBranchId = "0001"
        ws.ExportRecord.ExportRegionCode = "NORTH"
        ws.ExportRecord.ExportTransactionData.ExpTranId = ws.TranRecord.TranId
        ws.ExportRecord.ExportTransactionData.ExpTranTypeCd = ws.TranRecord.TranTypeCd
        ws.ExportRecord.ExportTransactionData.ExpTranCatCd = ws.TranRecord.TranCatCd
        ws.ExportRecord.ExportTransactionData.ExpTranSource = ws.TranRecord.TranSource
        ws.ExportRecord.ExportTransactionData.ExpTranDesc = ws.TranRecord.TranDesc
        ws.ExportRecord.ExportTransactionData.ExpTranAmt = ws.TranRecord.TranAmt
        ws.ExportRecord.ExportTransactionData.ExpTranMerchantId = ws.TranRecord.TranMerchantId
        ws.ExportRecord.ExportTransactionData.ExpTranMerchantName = ws.TranRecord.TranMerchantName
        ws.ExportRecord.ExportTransactionData.ExpTranMerchantCity = ws.TranRecord.TranMerchantCity
        ws.ExportRecord.ExportTransactionData.ExpTranMerchantZip = ws.TranRecord.TranMerchantZip
        ws.ExportRecord.ExportTransactionData.ExpTranCardNum = ws.TranRecord.TranCardNum
        ws.ExportRecord.ExportTransactionData.ExpTranOrigTs = ws.TranRecord.TranOrigTs
        ws.ExportRecord.ExportTransactionData.ExpTranProcTs = ws.TranRecord.TranProcTs
        cobolGenWrite("EXPORT-OUTPUT", &ws.ExportRecord, []int{1, 26, 10, 1, 15, 9, 4, 5, 460, 9, 25, 25, 25, 50, 50, 50, 2, 3, 10, 15, 15, 9, 20, 10, 10, 1, 3, 134, 11, 1, 12, 12, 12, 10, 10, 10, 12, 12, 10, 10, 352, 16, 2, 4, 10, 100, 11, 9, 50, 50, 10, 16, 26, 26, 140, 16, 9, 11, 427, 16, 11, 3, 50, 10, 1, 373}, []bool{false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, true, true, true, false, false, false, true, true, false, false, false, false, false, false, false, false, true, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false}, false, &ws.WsFileStatusArea.WsExportStatus, &cobolIoErr)
        if !(((ws.WsFileStatusArea.WsExportStatus == "00"))) {
            fmt.Println("ERROR: Writing export record, Status: ", ws.WsFileStatusArea.WsExportStatus)
            para_f9999AbendProgram()
            if goback { return }
        }
        ws.WsExportStatistics.WsTranRecordsExported = cToInt(cRatAdd(cRat(ws.WsExportStatistics.WsTranRecordsExported, 0), cRatLit("1")), 0, false, 999999999, &cobolSizeErr)
        ws.WsExportStatistics.WsTotalRecordsExported = cToInt(cRatAdd(cRat(ws.WsExportStatistics.WsTotalRecordsExported, 0), cRatLit("1")), 0, false, 999999999, &cobolSizeErr)
    }
    para_f5500ExportCards = func() {
        fmt.Println("CBEXPORT: Processing card records")
        para_f5600ReadCardRecord()
        if goback { return }
        for !(((ws.WsFileStatusArea.WsCardStatus == "10"))) {
            para_f5700CreateCardExportRecord()
            if goback { return }
            para_f5600ReadCardRecord()
            if goback { return }
        }
        fmt.Println("CBEXPORT: Cards exported: ")
    }
    para_wsCardRecordsExported = func() {
    }
    para_f5600ReadCardRecord = func() {
        cobolGenRead("CARD-INPUT", &ws.CardRecord, []int{16, 11, 3, 50, 10, 1, 59}, []bool{false, false, false, false, false, false, false}, &ws.CardRecord.CardNum, []int{16}, []bool{false}, false, &ws.WsFileStatusArea.WsCardStatus, &cobolIoErr)
        if !(((ws.WsFileStatusArea.WsCardStatus == "00"))) && !(((ws.WsFileStatusArea.WsCardStatus == "10"))) {
            fmt.Println("ERROR: Reading CARD-INPUT, Status: ", ws.WsFileStatusArea.WsCardStatus)
            para_f9999AbendProgram()
            if goback { return }
        }
    }
    para_f5700CreateCardExportRecord = func() {
        ws.ExportRecord = ExportRecord{}
        ws.ExportRecord.ExportRecType = "D"
        ws.ExportRecord.ExportTimestamp = ws.WsExportControl.WsFormattedTimestamp
        ws.WsExportControl.WsSequenceCounter = cToInt(cRatAdd(cRat(ws.WsExportControl.WsSequenceCounter, 0), cRatLit("1")), 0, false, 999999999, &cobolSizeErr)
        ws.ExportRecord.ExportSequenceNum = ws.WsExportControl.WsSequenceCounter
        ws.ExportRecord.ExportBranchId = "0001"
        ws.ExportRecord.ExportRegionCode = "NORTH"
        ws.ExportRecord.ExportCardData.ExpCardNum = ws.CardRecord.CardNum
        ws.ExportRecord.ExportCardData.ExpCardAcctId = ws.CardRecord.CardAcctId
        ws.ExportRecord.ExportCardData.ExpCardCvvCd = ws.CardRecord.CardCvvCd
        ws.ExportRecord.ExportCardData.ExpCardEmbossedName = ws.CardRecord.CardEmbossedName
        ws.ExportRecord.ExportCardData.ExpCardExpiraionDate = ws.CardRecord.CardExpiraionDate
        ws.ExportRecord.ExportCardData.ExpCardActiveStatus = ws.CardRecord.CardActiveStatus
        cobolGenWrite("EXPORT-OUTPUT", &ws.ExportRecord, []int{1, 26, 10, 1, 15, 9, 4, 5, 460, 9, 25, 25, 25, 50, 50, 50, 2, 3, 10, 15, 15, 9, 20, 10, 10, 1, 3, 134, 11, 1, 12, 12, 12, 10, 10, 10, 12, 12, 10, 10, 352, 16, 2, 4, 10, 100, 11, 9, 50, 50, 10, 16, 26, 26, 140, 16, 9, 11, 427, 16, 11, 3, 50, 10, 1, 373}, []bool{false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, true, true, true, false, false, false, true, true, false, false, false, false, false, false, false, false, true, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false}, false, &ws.WsFileStatusArea.WsExportStatus, &cobolIoErr)
        if !(((ws.WsFileStatusArea.WsExportStatus == "00"))) {
            fmt.Println("ERROR: Writing export record, Status: ", ws.WsFileStatusArea.WsExportStatus)
            para_f9999AbendProgram()
            if goback { return }
        }
        ws.WsExportStatistics.WsCardRecordsExported = cToInt(cRatAdd(cRat(ws.WsExportStatistics.WsCardRecordsExported, 0), cRatLit("1")), 0, false, 999999999, &cobolSizeErr)
        ws.WsExportStatistics.WsTotalRecordsExported = cToInt(cRatAdd(cRat(ws.WsExportStatistics.WsTotalRecordsExported, 0), cRatLit("1")), 0, false, 999999999, &cobolSizeErr)
    }
    para_f6000Finalize = func() {
        cobolGenClose("CUSTOMER-INPUT", &ws.WsFileStatusArea.WsCustomerStatus)
        cobolGenClose("ACCOUNT-INPUT", &ws.WsFileStatusArea.WsAccountStatus)
        cobolGenClose("XREF-INPUT", &ws.WsFileStatusArea.WsXrefStatus)
        cobolGenClose("TRANSACTION-INPUT", &ws.WsFileStatusArea.WsTransactionStatus)
        cobolGenClose("CARD-INPUT", &ws.WsFileStatusArea.WsCardStatus)
        cobolGenClose("EXPORT-OUTPUT", &ws.WsFileStatusArea.WsExportStatus)
        fmt.Println("CBEXPORT: Export completed")
        fmt.Println("CBEXPORT: Customers Exported: ", ws.WsExportStatistics.WsCustomerRecordsExported)
        fmt.Println("CBEXPORT: Accounts Exported: ", ws.WsExportStatistics.WsAccountRecordsExported)
        fmt.Println("CBEXPORT: XRefs Exported: ", ws.WsExportStatistics.WsXrefRecordsExported)
        fmt.Println("CBEXPORT: Transactions Exported: ", ws.WsExportStatistics.WsTranRecordsExported)
        fmt.Println("CBEXPORT: Cards Exported: ", ws.WsExportStatistics.WsCardRecordsExported)
        fmt.Println("CBEXPORT: Total Records Exported: ")
    }
    para_wsTotalRecordsExported = func() {
    }
    para_f9999AbendProgram = func() {
        fmt.Println("CBEXPORT: ABENDING PROGRAM")
        cobolCall("CEE3ABD")
    }
    para_f0000MainProcessing()
}

func main() {

    Executar_Cbexport()
    fmt.Println("[CERTIFICADO GO] CBEXPORT OK")
}