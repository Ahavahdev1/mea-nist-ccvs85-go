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
    FdStmtfileRec string
    FdHtmlfileRec string
    TrnxRecord TrnxRecord
    CardXrefRecord CardXrefRecord
    CustomerRecord CustomerRecord
    AccountRecord AccountRecord
    CompVariables CompVariables
    Comp3Variables Comp3Variables
    MiscVariables MiscVariables
    WsM03bArea WsM03bArea
    StatementLines StatementLines
    HtmlLines HtmlLines
    WsTrnxTable WsTrnxTable
    WsTrnTblCntr WsTrnTblCntr
    Psaptr int64
    BumpTiot int64
    TiotIndex int64
}

type TrnxRecord_TrnxKey struct {
    TrnxCardNum string
    TrnxId string
}

type TrnxRecord_TrnxRest struct {
    TrnxTypeCd string
    TrnxCatCd int64
    TrnxSource string
    TrnxDesc string
    TrnxAmt int64
    TrnxMerchantId int64
    TrnxMerchantName string
    TrnxMerchantCity string
    TrnxMerchantZip string
    TrnxOrigTs string
    TrnxProcTs string
    Filler1 string
}

type TrnxRecord struct {
    TrnxKey TrnxRecord_TrnxKey
    TrnxRest TrnxRecord_TrnxRest
}

type CardXrefRecord struct {
    XrefCardNum string
    XrefCustId int64
    XrefAcctId int64
    Filler2 string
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
    CustDobYyyymmdd string
    CustEftAccountId string
    CustPriCardHolderInd string
    CustFicoCreditScore int64
    Filler3 string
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
    Filler4 string
}

type CompVariables struct {
    CrCnt int64
    TrCnt int64
    CrJmp int64
    TrJmp int64
}

type Comp3Variables struct {
    WsTotalAmt int64
}

type MiscVariables struct {
    WsFlDd string
    WsTrnAmt int64
    WsSaveCard string
    EndOfFile string
}

type WsM03bArea struct {
    WsM03bDd string
    WsM03bOper string
    WsM03bRc string
    WsM03bKey string
    WsM03bKeyLn int64
    WsM03bFldt string
}

type StatementLines_StLine0 struct {
    Filler5 string
    Filler6 string
    Filler7 string
}

type StatementLines_StLine1 struct {
    StName string
    Filler8 string
}

type StatementLines_StLine2 struct {
    StAdd1 string
    Filler9 string
}

type StatementLines_StLine3 struct {
    StAdd2 string
    Filler10 string
}

type StatementLines_StLine4 struct {
    StAdd3 string
}

type StatementLines_StLine5 struct {
    Filler11 string
}

type StatementLines_StLine6 struct {
    Filler12 string
    Filler13 string
    Filler14 string
}

type StatementLines_StLine7 struct {
    Filler15 string
    StAcctId string
    Filler16 string
}

type StatementLines_StLine8 struct {
    Filler17 string
    StCurrBal int64
    Filler18 string
    Filler19 string
}

type StatementLines_StLine9 struct {
    Filler20 string
    StFicoScore string
    Filler21 string
}

type StatementLines_StLine10 struct {
    Filler22 string
}

type StatementLines_StLine11 struct {
    Filler23 string
    Filler24 string
    Filler25 string
}

type StatementLines_StLine12 struct {
    Filler26 string
}

type StatementLines_StLine13 struct {
    Filler27 string
    Filler28 string
    Filler29 string
}

type StatementLines_StLine14 struct {
    StTranid string
    Filler30 string
    StTrandt string
    Filler31 string
    StTranamt int64
}

type StatementLines_StLine14a struct {
    Filler32 string
    Filler33 string
    Filler34 string
    StTotalTramt int64
}

type StatementLines_StLine15 struct {
    Filler35 string
    Filler36 string
    Filler37 string
}

type StatementLines struct {
    StLine0 StatementLines_StLine0
    StLine1 StatementLines_StLine1
    StLine2 StatementLines_StLine2
    StLine3 StatementLines_StLine3
    StLine4 StatementLines_StLine4
    StLine5 StatementLines_StLine5
    StLine6 StatementLines_StLine6
    StLine7 StatementLines_StLine7
    StLine8 StatementLines_StLine8
    StLine9 StatementLines_StLine9
    StLine10 StatementLines_StLine10
    StLine11 StatementLines_StLine11
    StLine12 StatementLines_StLine12
    StLine13 StatementLines_StLine13
    StLine14 StatementLines_StLine14
    StLine14a StatementLines_StLine14a
    StLine15 StatementLines_StLine15
}

type HtmlLines_HtmlL11 struct {
    Filler38 string
    L11Acct string
    Filler39 string
}

type HtmlLines_HtmlL23 struct {
    Filler40 string
    L23Name string
}

type HtmlLines struct {
    HtmlFixedLn string
    HtmlL11 HtmlLines_HtmlL11
    HtmlL23 HtmlLines_HtmlL23
    HtmlAddrLn string
    HtmlBsicLn string
    HtmlTranLn string
}

type WsTrnxTable_WsCardTbl_WsTranTbl struct {
    WsTranNum string
    WsTranRest string
}

type WsTrnxTable_WsCardTbl struct {
    WsCardNum string
    WsTranTbl [10]WsTrnxTable_WsCardTbl_WsTranTbl
}

type WsTrnxTable struct {
    WsCardTbl [51]WsTrnxTable_WsCardTbl
}

type WsTrnTblCntr_WsTrnTblCtr struct {
    WsTrct int64
}

type WsTrnTblCntr struct {
    WsTrnTblCtr [51]WsTrnTblCntr_WsTrnTblCtr
}

type PsaBlock struct {
    Filler41 string
    TcbPoint int64
}

type TcbBlock struct {
    Filler42 string
    TiotPoint int64
}

type TiotBlock struct {
    Tiotnjob string
    Tiotjstp string
    Tiotpstp string
}

type TiotEntry_TiotSeg struct {
    TioLen string
    Filler43 string
    Tiocddnm string
    Filler44 string
    UcbAddr string
}

type TiotEntry struct {
    TiotSeg TiotEntry_TiotSeg
    Filler45 string
}


func Executar_Cbstm03a() {
    var ws WorkingStorage
    ws.CompVariables.CrCnt = 0
    ws.CompVariables.TrCnt = 0
    ws.CompVariables.CrJmp = 0
    ws.CompVariables.TrJmp = 0
    ws.Comp3Variables.WsTotalAmt = 0
    ws.MiscVariables.WsFlDd = "TRNXFILE"
    ws.MiscVariables.WsTrnAmt = 0
    ws.MiscVariables.WsSaveCard = ""
    ws.MiscVariables.EndOfFile = "N"
    ws.StatementLines.StLine0.Filler5 = ""
    ws.StatementLines.StLine0.Filler6 = ""
    ws.StatementLines.StLine0.Filler7 = ""
    ws.StatementLines.StLine1.Filler8 = ""
    ws.StatementLines.StLine2.Filler9 = ""
    ws.StatementLines.StLine3.Filler10 = ""
    ws.StatementLines.StLine5.Filler11 = ""
    ws.StatementLines.StLine6.Filler12 = ""
    ws.StatementLines.StLine6.Filler13 = "Basic Details"
    ws.StatementLines.StLine6.Filler14 = ""
    ws.StatementLines.StLine7.Filler15 = "Account ID :"
    ws.StatementLines.StLine7.Filler16 = ""
    ws.StatementLines.StLine8.Filler17 = "Current Balance :"
    ws.StatementLines.StLine8.Filler18 = ""
    ws.StatementLines.StLine8.Filler19 = ""
    ws.StatementLines.StLine9.Filler20 = "FICO Score :"
    ws.StatementLines.StLine9.Filler21 = ""
    ws.StatementLines.StLine10.Filler22 = ""
    ws.StatementLines.StLine11.Filler23 = ""
    ws.StatementLines.StLine11.Filler24 = "TRANSACTION SUMMARY "
    ws.StatementLines.StLine11.Filler25 = ""
    ws.StatementLines.StLine12.Filler26 = ""
    ws.StatementLines.StLine13.Filler27 = "Tran ID "
    ws.StatementLines.StLine13.Filler28 = "Tran Details "
    ws.StatementLines.StLine13.Filler29 = " Tran Amount"
    ws.StatementLines.StLine14.Filler30 = " "
    ws.StatementLines.StLine14.Filler31 = "$"
    ws.StatementLines.StLine14a.Filler32 = "Total EXP:"
    ws.StatementLines.StLine14a.Filler33 = ""
    ws.StatementLines.StLine14a.Filler34 = "$"
    ws.StatementLines.StLine15.Filler35 = ""
    ws.StatementLines.StLine15.Filler36 = ""
    ws.StatementLines.StLine15.Filler37 = ""
    ws.HtmlLines.HtmlL11.Filler38 = "<h3>Statement for Account Number: "
    ws.HtmlLines.HtmlL11.Filler39 = "</h3>"
    ws.HtmlLines.HtmlL23.Filler40 = "<p style=\"font-size:16px\">"
    ws.BumpTiot = 0
    _ = ws
    var returnCode int64; _ = returnCode
    var alignPsa int64; _ = alignPsa
    var psaBlock PsaBlock; _ = psaBlock
    var tcbBlock TcbBlock; _ = tcbBlock
    var tiotBlock TiotBlock; _ = tiotBlock
    var tiotEntry TiotEntry; _ = tiotEntry
    goback := false; _ = goback
    cobolSizeErr := false; _ = cobolSizeErr
    cobolIoErr := false; _ = cobolIoErr
    var para_f0000Start, para_f1000Mainline, para_f9999Goback, para_f1000XreffileGetNext, para_f2000CustfileGet, para_f3000AcctfileGet, para_f4000TrnxfileGet, para_f5000CreateStatement, para_f5100WriteHtmlHeader, para_f5100Exit, para_f5200WriteHtmlNmadbs, para_f5200Exit, para_f6000WriteTrans, para_f8100FileOpen, para_f8100TrnxfileOpen, para_f8200XreffileOpen, para_f8300CustfileOpen, para_f8400AcctfileOpen, para_f8500ReadtrnxRead, para_f8599Exit, para_f9100TrnxfileClose, para_f9200XreffileClose, para_f9300CustfileClose, para_f9400AcctfileClose, para_f9999AbendProgram func()
    _ = para_f0000Start
    _ = para_f1000Mainline
    _ = para_f9999Goback
    _ = para_f1000XreffileGetNext
    _ = para_f2000CustfileGet
    _ = para_f3000AcctfileGet
    _ = para_f4000TrnxfileGet
    _ = para_f5000CreateStatement
    _ = para_f5100WriteHtmlHeader
    _ = para_f5100Exit
    _ = para_f5200WriteHtmlNmadbs
    _ = para_f5200Exit
    _ = para_f6000WriteTrans
    _ = para_f8100FileOpen
    _ = para_f8100TrnxfileOpen
    _ = para_f8200XreffileOpen
    _ = para_f8300CustfileOpen
    _ = para_f8400AcctfileOpen
    _ = para_f8500ReadtrnxRead
    _ = para_f8599Exit
    _ = para_f9100TrnxfileClose
    _ = para_f9200XreffileClose
    _ = para_f9300CustfileClose
    _ = para_f9400AcctfileClose
    _ = para_f9999AbendProgram
    para_f0000Start = func() {
        switch ws.MiscVariables.WsFlDd {
        case "TRNXFILE' ALTER 8100-FILE-OPEN TO PROCEED TO 8100-TRNXFILE-OPE":
            para_f8100FileOpen(); return
        case "XREFFILE' ALTER 8100-FILE-OPEN TO PROCEED TO 8200-XREFFILE-OPE":
            para_f8100FileOpen(); return
        case "CUSTFILE' ALTER 8100-FILE-OPEN TO PROCEED TO 8300-CUSTFILE-OPE":
            para_f8100FileOpen(); return
        case "ACCTFILE' ALTER 8100-FILE-OPEN TO PROCEED TO 8400-ACCTFILE-OPE":
            para_f8100FileOpen(); return
        case "READTRNX":
            para_f8500ReadtrnxRead(); return
        default:
            para_f9999Goback(); return
        }
    }
    para_f1000Mainline = func() {
        for !(strings.TrimRight(ws.MiscVariables.EndOfFile, " ") == strings.TrimRight("Y", " ")) {
            if strings.TrimRight(ws.MiscVariables.EndOfFile, " ") == strings.TrimRight("N", " ") {
                para_f1000XreffileGetNext()
                if goback { return }
                if strings.TrimRight(ws.MiscVariables.EndOfFile, " ") == strings.TrimRight("N", " ") {
                    para_f2000CustfileGet()
                    if goback { return }
                    para_f3000AcctfileGet()
                    if goback { return }
                    para_f5000CreateStatement()
                    if goback { return }
                    ws.CompVariables.CrJmp = 1
                    ws.Comp3Variables.WsTotalAmt = 0
                    para_f4000TrnxfileGet()
                    if goback { return }
                }
            }
        }
        para_f9100TrnxfileClose()
        if goback { return }
        para_f9200XreffileClose()
        if goback { return }
        para_f9300CustfileClose()
        if goback { return }
        para_f9400AcctfileClose()
        if goback { return }
        cobolGenClose("STMT-FILE", nil)
        cobolGenClose("HTML-FILE", nil)
    }
    para_f9999Goback = func() {
        goback = true; return
    }
    para_f1000XreffileGetNext = func() {
        ws.WsM03bArea.WsM03bDd = "XREFFILE"
        ws.WsM03bArea.WsM03bRc = "0"
        ws.WsM03bArea.WsM03bFldt = ""
        cobolCall("CBSTM03B", &ws.WsM03bArea)
        switch ws.WsM03bArea.WsM03bRc {
        case "00", "10":
            ws.MiscVariables.EndOfFile = "Y"
        default:
            fmt.Println("ERROR READING XREFFILE")
            fmt.Println("RETURN CODE: ", ws.WsM03bArea.WsM03bRc)
            para_f9999AbendProgram()
            if goback { return }
        }
    }
    para_f2000CustfileGet = func() {
        ws.WsM03bArea.WsM03bDd = "CUSTFILE"
        ws.WsM03bArea.WsM03bKey = fmt.Sprint(ws.CardXrefRecord.XrefCustId)
        ws.WsM03bArea.WsM03bKeyLn = 0
        ws.WsM03bArea.WsM03bKeyLn = cToInt(cRatLit("0"), 0, false, 9999, &cobolSizeErr)
        ws.WsM03bArea.WsM03bRc = "0"
        ws.WsM03bArea.WsM03bFldt = ""
        cobolCall("CBSTM03B", &ws.WsM03bArea)
        switch ws.WsM03bArea.WsM03bRc {
        case "00":
        default:
            fmt.Println("ERROR READING CUSTFILE")
            fmt.Println("RETURN CODE: ", ws.WsM03bArea.WsM03bRc)
            para_f9999AbendProgram()
            if goback { return }
        }
    }
    para_f3000AcctfileGet = func() {
        ws.WsM03bArea.WsM03bDd = "ACCTFILE"
        ws.WsM03bArea.WsM03bKey = fmt.Sprint(ws.CardXrefRecord.XrefAcctId)
        ws.WsM03bArea.WsM03bKeyLn = 0
        ws.WsM03bArea.WsM03bKeyLn = cToInt(cRatLit("0"), 0, false, 9999, &cobolSizeErr)
        ws.WsM03bArea.WsM03bRc = "0"
        ws.WsM03bArea.WsM03bFldt = ""
        cobolCall("CBSTM03B", &ws.WsM03bArea)
        switch ws.WsM03bArea.WsM03bRc {
        case "00":
        default:
            fmt.Println("ERROR READING ACCTFILE")
            fmt.Println("RETURN CODE: ", ws.WsM03bArea.WsM03bRc)
            para_f9999AbendProgram()
            if goback { return }
        }
    }
    para_f4000TrnxfileGet = func() {
        for ws.CompVariables.CrJmp = 1; !(ws.CompVariables.CrJmp > ws.CompVariables.CrCnt || (ws.WsTrnxTable.WsCardTbl[cobolIdx(ws.CompVariables.CrJmp, len(ws.WsTrnxTable.WsCardTbl))].WsCardNum > ws.CardXrefRecord.XrefCardNum)); ws.CompVariables.CrJmp += 1 {
            if strings.TrimRight(ws.CardXrefRecord.XrefCardNum, " ") == strings.TrimRight(ws.WsTrnxTable.WsCardTbl[cobolIdx(ws.CompVariables.CrJmp, len(ws.WsTrnxTable.WsCardTbl))].WsCardNum, " ") {
                ws.TrnxRecord.TrnxKey.TrnxCardNum = ws.WsTrnxTable.WsCardTbl[cobolIdx(ws.CompVariables.CrJmp, len(ws.WsTrnxTable.WsCardTbl))].WsCardNum
                for ws.CompVariables.TrJmp = 1; !((ws.CompVariables.TrJmp > ws.WsTrnTblCntr.WsTrnTblCtr[cobolIdx(ws.CompVariables.CrJmp, len(ws.WsTrnTblCntr.WsTrnTblCtr))].WsTrct)); ws.CompVariables.TrJmp += 1 {
                    ws.TrnxRecord.TrnxKey.TrnxId = ws.WsTrnxTable.WsCardTbl[cobolIdx(ws.CompVariables.CrJmp, len(ws.WsTrnxTable.WsCardTbl))].WsTranTbl[cobolIdx(ws.CompVariables.TrJmp, len(ws.WsTrnxTable.WsCardTbl[cobolIdx(ws.CompVariables.CrJmp, len(ws.WsTrnxTable.WsCardTbl))].WsTranTbl))].WsTranNum
                    para_f6000WriteTrans()
                    if goback { return }
                    ws.Comp3Variables.WsTotalAmt = cToInt(cRatAdd(cRat(ws.Comp3Variables.WsTotalAmt, 2), cRat(ws.TrnxRecord.TrnxRest.TrnxAmt, 2)), 2, false, 99999999999, &cobolSizeErr)
                }
            }
        }
        ws.MiscVariables.WsTrnAmt = ws.Comp3Variables.WsTotalAmt
        ws.StatementLines.StLine14a.StTotalTramt = cRescale(ws.MiscVariables.WsTrnAmt, 2, 0)
        cobolGenWrite("STMT-FILE", &ws.StatementLines.StLine12, []int{80}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("STMT-FILE", &ws.StatementLines.StLine14a, []int{10, 56, 1, 1}, []bool{false, false, false, false}, false, nil, &cobolIoErr)
        cobolGenWrite("STMT-FILE", &ws.StatementLines.StLine15, []int{32, 16, 32}, []bool{false, false, false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
    }
    para_f5000CreateStatement = func() {
        ws.StatementLines = StatementLines{}
        cobolGenWrite("STMT-FILE", &ws.StatementLines.StLine0, []int{31, 18, 31}, []bool{false, false, false}, false, nil, &cobolIoErr)
        para_f5100WriteHtmlHeader()
        if goback { return }
        ws.StatementLines.StLine1.StName = ws.CustomerRecord.CustFirstName + " " + ws.CustomerRecord.CustMiddleName + " " + ws.CustomerRecord.CustLastName + " "
        ws.StatementLines.StLine2.StAdd1 = ws.CustomerRecord.CustAddrLine1
        ws.StatementLines.StLine3.StAdd2 = ws.CustomerRecord.CustAddrLine2
        ws.StatementLines.StLine4.StAdd3 = ws.CustomerRecord.CustAddrLine3 + " " + ws.CustomerRecord.CustAddrStateCd + " " + ws.CustomerRecord.CustAddrCountryCd + " " + ws.CustomerRecord.CustAddrZip + " "
        ws.StatementLines.StLine7.StAcctId = fmt.Sprint(ws.AccountRecord.AcctId)
        ws.StatementLines.StLine8.StCurrBal = cRescale(ws.AccountRecord.AcctCurrBal, 2, 0)
        ws.StatementLines.StLine9.StFicoScore = fmt.Sprint(ws.CustomerRecord.CustFicoCreditScore)
        para_f5200WriteHtmlNmadbs()
        if goback { return }
        cobolGenWrite("STMT-FILE", &ws.StatementLines.StLine1, []int{75, 5}, []bool{false, false}, false, nil, &cobolIoErr)
        cobolGenWrite("STMT-FILE", &ws.StatementLines.StLine2, []int{50, 30}, []bool{false, false}, false, nil, &cobolIoErr)
        cobolGenWrite("STMT-FILE", &ws.StatementLines.StLine3, []int{50, 30}, []bool{false, false}, false, nil, &cobolIoErr)
        cobolGenWrite("STMT-FILE", &ws.StatementLines.StLine4, []int{80}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("STMT-FILE", &ws.StatementLines.StLine5, []int{80}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("STMT-FILE", &ws.StatementLines.StLine6, []int{33, 14, 33}, []bool{false, false, false}, false, nil, &cobolIoErr)
        cobolGenWrite("STMT-FILE", &ws.StatementLines.StLine5, []int{80}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("STMT-FILE", &ws.StatementLines.StLine7, []int{20, 20, 40}, []bool{false, false, false}, false, nil, &cobolIoErr)
        cobolGenWrite("STMT-FILE", &ws.StatementLines.StLine8, []int{20, 9, 7, 40}, []bool{false, false, false, false}, false, nil, &cobolIoErr)
        cobolGenWrite("STMT-FILE", &ws.StatementLines.StLine9, []int{20, 20, 40}, []bool{false, false, false}, false, nil, &cobolIoErr)
        cobolGenWrite("STMT-FILE", &ws.StatementLines.StLine10, []int{80}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("STMT-FILE", &ws.StatementLines.StLine11, []int{30, 20, 30}, []bool{false, false, false}, false, nil, &cobolIoErr)
        cobolGenWrite("STMT-FILE", &ws.StatementLines.StLine12, []int{80}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("STMT-FILE", &ws.StatementLines.StLine13, []int{16, 51, 13}, []bool{false, false, false}, false, nil, &cobolIoErr)
        cobolGenWrite("STMT-FILE", &ws.StatementLines.StLine12, []int{80}, []bool{false}, false, nil, &cobolIoErr)
    }
    para_f5100WriteHtmlHeader = func() {
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        ws.HtmlLines.HtmlL11.L11Acct = fmt.Sprint(ws.AccountRecord.AcctId)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlL11, []int{34, 20, 5}, []bool{false, false, false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
    }
    para_f5100Exit = func() {
    }
    para_f5200WriteHtmlNmadbs = func() {
        ws.HtmlLines.HtmlL23.L23Name = ws.StatementLines.StLine1.StName
        ws.FdHtmlfileRec = ""
        ws.FdHtmlfileRec = "<p style=\"font-size:16px\">" + ws.HtmlLines.HtmlL23.L23Name + "  " + "</p>"
        cobolGenWrite("HTML-FILE", &ws.FdHtmlfileRec, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        ws.HtmlLines.HtmlAddrLn = ""
        ws.HtmlLines.HtmlAddrLn = "<p>" + ws.StatementLines.StLine2.StAdd1 + "  " + "</p>"
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlAddrLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        ws.HtmlLines.HtmlAddrLn = ""
        ws.HtmlLines.HtmlAddrLn = "<p>" + ws.StatementLines.StLine3.StAdd2 + "  " + "</p>"
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlAddrLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        ws.HtmlLines.HtmlAddrLn = ""
        ws.HtmlLines.HtmlAddrLn = "<p>" + ws.StatementLines.StLine4.StAdd3 + "  " + "</p>"
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlAddrLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        ws.HtmlLines.HtmlBsicLn = ""
        ws.HtmlLines.HtmlBsicLn = "<p>Account ID         : " + ws.StatementLines.StLine7.StAcctId + "</p>"
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlBsicLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        ws.HtmlLines.HtmlBsicLn = ""
        ws.HtmlLines.HtmlBsicLn = "<p>Current Balance    : " + fmt.Sprintf("%09d", ws.StatementLines.StLine8.StCurrBal) + "</p>"
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlBsicLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        ws.HtmlLines.HtmlBsicLn = ""
        ws.HtmlLines.HtmlBsicLn = "<p>FICO Score         : " + ws.StatementLines.StLine9.StFicoScore + "</p>"
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlBsicLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
    }
    para_f5200Exit = func() {
    }
    para_f6000WriteTrans = func() {
        ws.StatementLines.StLine14.StTranid = ws.TrnxRecord.TrnxKey.TrnxId
        ws.StatementLines.StLine14.StTrandt = ws.TrnxRecord.TrnxRest.TrnxDesc
        ws.StatementLines.StLine14.StTranamt = cRescale(ws.TrnxRecord.TrnxRest.TrnxAmt, 2, 0)
        cobolGenWrite("STMT-FILE", &ws.StatementLines.StLine14, []int{16, 1, 49, 1, 1}, []bool{false, false, false, false, false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        ws.HtmlLines.HtmlTranLn = ""
        ws.HtmlLines.HtmlTranLn = "<p>" + ws.StatementLines.StLine14.StTranid + "</p>"
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlTranLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        ws.HtmlLines.HtmlTranLn = ""
        ws.HtmlLines.HtmlTranLn = "<p>" + ws.StatementLines.StLine14.StTrandt + "</p>"
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlTranLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        ws.HtmlLines.HtmlTranLn = ""
        ws.HtmlLines.HtmlTranLn = "<p>" + fmt.Sprintf("%01d", ws.StatementLines.StLine14.StTranamt) + "</p>"
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlTranLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
        cobolGenWrite("HTML-FILE", &ws.HtmlLines.HtmlFixedLn, []int{100}, []bool{false}, false, nil, &cobolIoErr)
    }
    para_f8100FileOpen = func() {
        para_f8100TrnxfileOpen(); return
    }
    para_f8100TrnxfileOpen = func() {
        ws.WsM03bArea.WsM03bDd = "TRNXFILE"
        ws.WsM03bArea.WsM03bRc = "0"
        cobolCall("CBSTM03B", &ws.WsM03bArea)
        if strings.TrimRight(ws.WsM03bArea.WsM03bRc, " ") == strings.TrimRight("00", " ") || strings.TrimRight(ws.WsM03bArea.WsM03bRc, " ") == strings.TrimRight("04", " ") {
        } else {
            fmt.Println("ERROR OPENING TRNXFILE")
            fmt.Println("RETURN CODE: ", ws.WsM03bArea.WsM03bRc)
            para_f9999AbendProgram()
            if goback { return }
        }
        ws.WsM03bArea.WsM03bFldt = ""
        cobolCall("CBSTM03B", &ws.WsM03bArea)
        if strings.TrimRight(ws.WsM03bArea.WsM03bRc, " ") == strings.TrimRight("00", " ") || strings.TrimRight(ws.WsM03bArea.WsM03bRc, " ") == strings.TrimRight("04", " ") {
        } else {
            fmt.Println("ERROR READING TRNXFILE")
            fmt.Println("RETURN CODE: ", ws.WsM03bArea.WsM03bRc)
            para_f9999AbendProgram()
            if goback { return }
        }
        ws.MiscVariables.WsSaveCard = ws.TrnxRecord.TrnxKey.TrnxCardNum
        ws.CompVariables.CrCnt = 1
        ws.CompVariables.TrCnt = 0
        ws.MiscVariables.WsFlDd = "READTRNX"
        para_f0000Start(); return
    }
    para_f8200XreffileOpen = func() {
        ws.WsM03bArea.WsM03bDd = "XREFFILE"
        ws.WsM03bArea.WsM03bRc = "0"
        cobolCall("CBSTM03B", &ws.WsM03bArea)
        if strings.TrimRight(ws.WsM03bArea.WsM03bRc, " ") == strings.TrimRight("00", " ") || strings.TrimRight(ws.WsM03bArea.WsM03bRc, " ") == strings.TrimRight("04", " ") {
        } else {
            fmt.Println("ERROR OPENING XREFFILE")
            fmt.Println("RETURN CODE: ", ws.WsM03bArea.WsM03bRc)
            para_f9999AbendProgram()
            if goback { return }
        }
        ws.MiscVariables.WsFlDd = "CUSTFILE"
        para_f0000Start(); return
    }
    para_f8300CustfileOpen = func() {
        ws.WsM03bArea.WsM03bDd = "CUSTFILE"
        ws.WsM03bArea.WsM03bRc = "0"
        cobolCall("CBSTM03B", &ws.WsM03bArea)
        if strings.TrimRight(ws.WsM03bArea.WsM03bRc, " ") == strings.TrimRight("00", " ") || strings.TrimRight(ws.WsM03bArea.WsM03bRc, " ") == strings.TrimRight("04", " ") {
        } else {
            fmt.Println("ERROR OPENING CUSTFILE")
            fmt.Println("RETURN CODE: ", ws.WsM03bArea.WsM03bRc)
            para_f9999AbendProgram()
            if goback { return }
        }
        ws.MiscVariables.WsFlDd = "ACCTFILE"
        para_f0000Start(); return
    }
    para_f8400AcctfileOpen = func() {
        ws.WsM03bArea.WsM03bDd = "ACCTFILE"
        ws.WsM03bArea.WsM03bRc = "0"
        cobolCall("CBSTM03B", &ws.WsM03bArea)
        if strings.TrimRight(ws.WsM03bArea.WsM03bRc, " ") == strings.TrimRight("00", " ") || strings.TrimRight(ws.WsM03bArea.WsM03bRc, " ") == strings.TrimRight("04", " ") {
        } else {
            fmt.Println("ERROR OPENING ACCTFILE")
            fmt.Println("RETURN CODE: ", ws.WsM03bArea.WsM03bRc)
            para_f9999AbendProgram()
            if goback { return }
        }
        para_f1000Mainline(); return
    }
    para_f8500ReadtrnxRead = func() {
        if strings.TrimRight(ws.MiscVariables.WsSaveCard, " ") == strings.TrimRight(ws.TrnxRecord.TrnxKey.TrnxCardNum, " ") {
            ws.CompVariables.TrCnt = cToInt(cRatAdd(cRat(ws.CompVariables.TrCnt, 0), cRatLit("1")), 0, false, 9999, &cobolSizeErr)
        } else {
            ws.WsTrnTblCntr.WsTrnTblCtr[cobolIdx(ws.CompVariables.CrCnt, len(ws.WsTrnTblCntr.WsTrnTblCtr))].WsTrct = ws.CompVariables.TrCnt
            ws.CompVariables.CrCnt = cToInt(cRatAdd(cRat(ws.CompVariables.CrCnt, 0), cRatLit("1")), 0, false, 9999, &cobolSizeErr)
            ws.CompVariables.TrCnt = 1
        }
        ws.WsTrnxTable.WsCardTbl[cobolIdx(ws.CompVariables.CrCnt, len(ws.WsTrnxTable.WsCardTbl))].WsCardNum = ws.TrnxRecord.TrnxKey.TrnxCardNum
        ws.WsTrnxTable.WsCardTbl[cobolIdx(ws.CompVariables.CrCnt, len(ws.WsTrnxTable.WsCardTbl))].WsTranTbl[cobolIdx(ws.CompVariables.TrCnt, len(ws.WsTrnxTable.WsCardTbl[cobolIdx(ws.CompVariables.CrCnt, len(ws.WsTrnxTable.WsCardTbl))].WsTranTbl))].WsTranNum = ws.TrnxRecord.TrnxKey.TrnxId
        ws.WsTrnxTable.WsCardTbl[cobolIdx(ws.CompVariables.CrCnt, len(ws.WsTrnxTable.WsCardTbl))].WsTranTbl[cobolIdx(ws.CompVariables.TrCnt, len(ws.WsTrnxTable.WsCardTbl[cobolIdx(ws.CompVariables.CrCnt, len(ws.WsTrnxTable.WsCardTbl))].WsTranTbl))].WsTranRest = fmt.Sprint(ws.TrnxRecord.TrnxRest)
        ws.MiscVariables.WsSaveCard = ws.TrnxRecord.TrnxKey.TrnxCardNum
        ws.WsM03bArea.WsM03bDd = "TRNXFILE"
        ws.WsM03bArea.WsM03bFldt = ""
        cobolCall("CBSTM03B", &ws.WsM03bArea)
        switch ws.WsM03bArea.WsM03bRc {
        case "00":
            para_f8500ReadtrnxRead(); return
        case "10":
            para_f8599Exit(); return
        default:
            fmt.Println("ERROR READING TRNXFILE")
            fmt.Println("RETURN CODE: ", ws.WsM03bArea.WsM03bRc)
            para_f9999AbendProgram()
            if goback { return }
        }
    }
    para_f8599Exit = func() {
        ws.WsTrnTblCntr.WsTrnTblCtr[cobolIdx(ws.CompVariables.CrCnt, len(ws.WsTrnTblCntr.WsTrnTblCtr))].WsTrct = ws.CompVariables.TrCnt
        ws.MiscVariables.WsFlDd = "XREFFILE"
        para_f0000Start(); return
    }
    para_f9100TrnxfileClose = func() {
        ws.WsM03bArea.WsM03bDd = "TRNXFILE"
        ws.WsM03bArea.WsM03bRc = "0"
        cobolCall("CBSTM03B", &ws.WsM03bArea)
        if strings.TrimRight(ws.WsM03bArea.WsM03bRc, " ") == strings.TrimRight("00", " ") || strings.TrimRight(ws.WsM03bArea.WsM03bRc, " ") == strings.TrimRight("04", " ") {
        } else {
            fmt.Println("ERROR CLOSING TRNXFILE")
            fmt.Println("RETURN CODE: ", ws.WsM03bArea.WsM03bRc)
            para_f9999AbendProgram()
            if goback { return }
        }
    }
    para_f9200XreffileClose = func() {
        ws.WsM03bArea.WsM03bDd = "XREFFILE"
        ws.WsM03bArea.WsM03bRc = "0"
        cobolCall("CBSTM03B", &ws.WsM03bArea)
        if strings.TrimRight(ws.WsM03bArea.WsM03bRc, " ") == strings.TrimRight("00", " ") || strings.TrimRight(ws.WsM03bArea.WsM03bRc, " ") == strings.TrimRight("04", " ") {
        } else {
            fmt.Println("ERROR CLOSING XREFFILE")
            fmt.Println("RETURN CODE: ", ws.WsM03bArea.WsM03bRc)
            para_f9999AbendProgram()
            if goback { return }
        }
    }
    para_f9300CustfileClose = func() {
        ws.WsM03bArea.WsM03bDd = "CUSTFILE"
        ws.WsM03bArea.WsM03bRc = "0"
        cobolCall("CBSTM03B", &ws.WsM03bArea)
        if strings.TrimRight(ws.WsM03bArea.WsM03bRc, " ") == strings.TrimRight("00", " ") || strings.TrimRight(ws.WsM03bArea.WsM03bRc, " ") == strings.TrimRight("04", " ") {
        } else {
            fmt.Println("ERROR CLOSING CUSTFILE")
            fmt.Println("RETURN CODE: ", ws.WsM03bArea.WsM03bRc)
            para_f9999AbendProgram()
            if goback { return }
        }
    }
    para_f9400AcctfileClose = func() {
        ws.WsM03bArea.WsM03bDd = "ACCTFILE"
        ws.WsM03bArea.WsM03bRc = "0"
        cobolCall("CBSTM03B", &ws.WsM03bArea)
        if strings.TrimRight(ws.WsM03bArea.WsM03bRc, " ") == strings.TrimRight("00", " ") || strings.TrimRight(ws.WsM03bArea.WsM03bRc, " ") == strings.TrimRight("04", " ") {
        } else {
            fmt.Println("ERROR CLOSING ACCTFILE")
            fmt.Println("RETURN CODE: ", ws.WsM03bArea.WsM03bRc)
            para_f9999AbendProgram()
            if goback { return }
        }
    }
    para_f9999AbendProgram = func() {
        fmt.Println("ABENDING PROGRAM")
        cobolCall("CEE3ABD")
    }
    ws.TiotIndex = tcbBlock.TiotPoint
    fmt.Println("Running JCL : ", tiotBlock.Tiotnjob, " Step ", tiotBlock.Tiotjstp)
    ws.BumpTiot = cToInt(cRatAdd(cRat(ws.BumpTiot, 0), cRatLit("0")), 0, false, 99999999, &cobolSizeErr)
    fmt.Println("DD Names from TIOT: ")
    for !(true || strings.TrimRight(tiotEntry.TiotSeg.TioLen, " ") == strings.TrimRight("", " ")) {
        if !(true) {
            fmt.Println(": ", tiotEntry.TiotSeg.Tiocddnm, " -- valid UCB")
        } else {
            fmt.Println(": ", tiotEntry.TiotSeg.Tiocddnm, " --  null UCB")
        }
        ws.BumpTiot = cToInt(cRatAdd(cRat(ws.BumpTiot, 0), cRatLit("0")), 0, false, 99999999, &cobolSizeErr)
    }
    if !(true) {
        fmt.Println(": ", tiotEntry.TiotSeg.Tiocddnm, " -- valid UCB")
    } else {
        fmt.Println(": ", tiotEntry.TiotSeg.Tiocddnm, " -- null  UCB")
    }
    cobolGenOpen("STMT-FILE", "STMTFILE", "OUTPUT", false, false, 0, 0, 0, 0, nil)
    cobolGenOpen("HTML-FILE", "HTMLFILE", "OUTPUT", false, false, 0, 0, 0, 0, nil)
}

func main() {

    Executar_Cbstm03a()
    fmt.Println("[CERTIFICADO GO] CBSTM03A OK")
}