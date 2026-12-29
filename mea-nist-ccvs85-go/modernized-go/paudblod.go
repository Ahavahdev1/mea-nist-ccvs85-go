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
    Infil1Rec string
    Infil2Rec Infil2Rec
    WsVariables WsVariables
    WsImsVariables WsImsVariables
    RootQualSsa RootQualSsa
    RootUnqualSsa RootUnqualSsa
    ChildUnqualSsa ChildUnqualSsa
    PrmInfo PrmInfo
    FuncCodes FuncCodes
    PendingAuthSummary PendingAuthSummary
    PendingAuthDetails PendingAuthDetails
}

type Infil2Rec struct {
    RootSegKey int64
    ChildSegRec string
}

type WsVariables_WkChkptId struct {
    Filler1 string
    WkChkptIdCtr int64
}

type WsVariables struct {
    WsPgmname string
    CurrentDate int64
    CurrentYyddd int64
    WsAuthDate int64
    WsExpiryDays int64
    WsDayDiff int64
    Idx int64
    WsCurrAppId int64
    WsNoChkp int64
    WsAuthSmryProcCnt int64
    WsTotRecWritten int64
    WsNoSumryRead int64
    WsNoSumryDeleted int64
    WsNoDtlRead int64
    WsNoDtlDeleted int64
    WsErrFlg string
    WsEndOfAuthdbFlag string
    WsMoreAuthsFlag string
    WsEndOfInfile1 string
    WsEndOfInfile2 string
    WsInfileStatus string
    WsInfil1Status string
    WsInfil2Status string
    EndRootSegFile string
    EndChildSegFile string
    WsCustidStatus string
    WkChkptId WsVariables_WkChkptId
}

type WsImsVariables struct {
    ImsReturnCode string
    WsImsPsbSchdFlg string
}

type RootQualSsa struct {
    QualSsaSegName string
    Filler2 string
    QualSsaKeyField string
    QualSsaRelOper string
    QualSsaKeyValue int64
    Filler3 string
}

type RootUnqualSsa struct {
    Filler4 string
    Filler5 string
}

type ChildUnqualSsa struct {
    Filler6 string
    Filler7 string
}

type PrmInfo struct {
    PExpiryDays int64
    Filler8 string
    PChkpFreq string
    Filler9 string
    PChkpDisFreq string
    Filler10 string
    PDebugFlag string
    Filler11 string
}

type FuncCodes struct {
    FuncGu string
    FuncGhu string
    FuncGn string
    FuncGhn string
    FuncGnp string
    FuncGhnp string
    FuncRepl string
    FuncIsrt string
    FuncDlet string
    Parmcount int64
}

type PendingAuthSummary struct {
    PaAcctId int64
    PaCustId int64
    PaAuthStatus string
    PaAccountStatus [5]string
    PaCreditLimit int64
    PaCashLimit int64
    PaCreditBalance int64
    PaCashBalance int64
    PaApprovedAuthCnt int64
    PaDeclinedAuthCnt int64
    PaApprovedAuthAmt int64
    PaDeclinedAuthAmt int64
    Filler12 string
}

type PendingAuthDetails_PaAuthorizationKey struct {
    PaAuthDate9c int64
    PaAuthTime9c int64
}

type PendingAuthDetails struct {
    PaAuthorizationKey PendingAuthDetails_PaAuthorizationKey
    PaAuthOrigDate string
    PaAuthOrigTime string
    PaCardNum string
    PaAuthType string
    PaCardExpiryDate string
    PaMessageType string
    PaMessageSource string
    PaAuthIdCode string
    PaAuthRespCode string
    PaAuthRespReason string
    PaProcessingCode int64
    PaTransactionAmt int64
    PaApprovedAmt int64
    PaMerchantCatagoryCode string
    PaAcqrCountryCode string
    PaPosEntryMode int64
    PaMerchantId string
    PaMerchantName string
    PaMerchantCity string
    PaMerchantState string
    PaMerchantZip string
    PaTransactionId string
    PaMatchStatus string
    PaAuthFraud string
    PaFraudRptDate string
    Filler13 string
}

type Pautbpcb struct {
    PautDbdname string
    PautSegLevel string
    PautPcbStatus string
    PautPcbProcopt string
    Filler14 int64
    PautSegName string
    PautKeyfbName int64
    PautNumSensegs int64
    PautKeyfb string
}


func Executar_Paudblod(ioPcbMask *string, pautbpcb *Pautbpcb) {
    var ws WorkingStorage
    ws.WsVariables.WsPgmname = "IMSUNLOD"
    ws.WsVariables.WsNoChkp = 0
    ws.WsVariables.WsAuthSmryProcCnt = 0
    ws.WsVariables.WsTotRecWritten = 0
    ws.WsVariables.WsNoSumryRead = 0
    ws.WsVariables.WsNoSumryDeleted = 0
    ws.WsVariables.WsNoDtlRead = 0
    ws.WsVariables.WsNoDtlDeleted = 0
    ws.WsVariables.WsErrFlg = "N"
    ws.WsVariables.WsEndOfAuthdbFlag = "N"
    ws.WsVariables.WsMoreAuthsFlag = "N"
    ws.WsVariables.WsEndOfInfile1 = ""
    ws.WsVariables.WsEndOfInfile2 = ""
    ws.WsVariables.WsInfileStatus = ""
    ws.WsVariables.WsInfil1Status = ""
    ws.WsVariables.WsInfil2Status = ""
    ws.WsVariables.EndRootSegFile = ""
    ws.WsVariables.EndChildSegFile = ""
    ws.WsVariables.WsCustidStatus = ""
    ws.WsVariables.WkChkptId.Filler1 = "RMAD"
    ws.WsVariables.WkChkptId.WkChkptIdCtr = 0
    ws.RootQualSsa.QualSsaSegName = "PAUTSUM0"
    ws.RootQualSsa.Filler2 = "("
    ws.RootQualSsa.QualSsaKeyField = "ACCNTID "
    ws.RootQualSsa.QualSsaRelOper = "EQ"
    ws.RootQualSsa.Filler3 = ")"
    ws.RootUnqualSsa.Filler4 = "PAUTSUM0"
    ws.RootUnqualSsa.Filler5 = " "
    ws.ChildUnqualSsa.Filler6 = "PAUTDTL1"
    ws.ChildUnqualSsa.Filler7 = " "
    ws.FuncCodes.FuncGu = "GU "
    ws.FuncCodes.FuncGhu = "GHU "
    ws.FuncCodes.FuncGn = "GN "
    ws.FuncCodes.FuncGhn = "GHN "
    ws.FuncCodes.FuncGnp = "GNP "
    ws.FuncCodes.FuncGhnp = "GHNP"
    ws.FuncCodes.FuncRepl = "REPL"
    ws.FuncCodes.FuncIsrt = "ISRT"
    ws.FuncCodes.FuncDlet = "DLET"
    ws.FuncCodes.Parmcount = 4
    _ = ws
    var returnCode int64; _ = returnCode

    goback := false; _ = goback
    cobolSizeErr := false; _ = cobolSizeErr
    cobolIoErr := false; _ = cobolIoErr
    var para_mainPara, para_f1000Initialize, para_f1000Exit, para_f2000ReadRootSegFile, para_f2000Exit, para_f2100InsertRootSeg, para_f2100Exit, para_f3000ReadChildSegFile, para_f3000Exit, para_f3100InsertChildSeg, para_f3100Exit, para_f3200InsertImsCall, para_f3200Exit, para_f4000FileClose, para_f4000Exit, para_f9999Abend, para_f9999Exit func()
    _ = para_mainPara
    _ = para_f1000Initialize
    _ = para_f1000Exit
    _ = para_f2000ReadRootSegFile
    _ = para_f2000Exit
    _ = para_f2100InsertRootSeg
    _ = para_f2100Exit
    _ = para_f3000ReadChildSegFile
    _ = para_f3000Exit
    _ = para_f3100InsertChildSeg
    _ = para_f3100Exit
    _ = para_f3200InsertImsCall
    _ = para_f3200Exit
    _ = para_f4000FileClose
    _ = para_f4000Exit
    _ = para_f9999Abend
    _ = para_f9999Exit
    para_mainPara = func() {
        // ENTRY 'DLITCBL'                 USING PAUTBPCB
        fmt.Println("STARTING PAUDBLOD")
        para_f1000Initialize()
        if goback { return }
        para_f2000ReadRootSegFile()
        if goback { return }
        para_f3000ReadChildSegFile()
        if goback { return }
        para_f4000FileClose()
        if goback { return }
        goback = true; return
    }
    para_f1000Initialize = func() {
        ws.WsVariables.CurrentDate = cobolNumval(time.Now().Format("060102"))
        ws.WsVariables.CurrentYyddd = cobolNumval(fmt.Sprintf("%02d%03d", time.Now().Year()%100, time.Now().YearDay()))
        fmt.Println("*-------------------------------------*")
        fmt.Println("TODAYS DATE            :", ws.WsVariables.CurrentDate)
        fmt.Println(" ")
        cobolGenOpen("INFILE1", "INFILE1", "INPUT", false, false, 0, 0, 0, 0, &ws.WsVariables.WsInfil1Status)
        if strings.TrimRight(ws.WsVariables.WsInfil1Status, " ") == strings.TrimRight("", " ") || strings.TrimRight(ws.WsVariables.WsInfil1Status, " ") == strings.TrimRight("00", " ") {
        } else {
            fmt.Println("ERROR IN OPENING INFILE1:", ws.WsVariables.WsInfil1Status)
            para_f9999Abend()
            if goback { return }
        }
        cobolGenOpen("INFILE2", "INFILE2", "INPUT", false, false, 0, 0, 0, 0, &ws.WsVariables.WsInfil2Status)
        if strings.TrimRight(ws.WsVariables.WsInfil2Status, " ") == strings.TrimRight("", " ") || strings.TrimRight(ws.WsVariables.WsInfil2Status, " ") == strings.TrimRight("00", " ") {
        } else {
            fmt.Println("ERROR IN OPENING INFILE2:", ws.WsVariables.WsInfil2Status)
            para_f9999Abend()
            if goback { return }
        }
    }
    para_f1000Exit = func() {
    }
    para_f2000ReadRootSegFile = func() {
        cobolGenRead("INFILE1", &ws.Infil1Rec, []int{100}, []bool{false}, nil, nil, nil, false, &ws.WsVariables.WsInfil1Status, &cobolIoErr)
        if strings.TrimRight(ws.WsVariables.WsInfil1Status, " ") == strings.TrimRight("", " ") || strings.TrimRight(ws.WsVariables.WsInfil1Status, " ") == strings.TrimRight("00", " ") {
            para_f2100InsertRootSeg()
            if goback { return }
        } else {
            if strings.TrimRight(ws.WsVariables.WsInfil1Status, " ") == strings.TrimRight("10", " ") {
                ws.WsVariables.EndRootSegFile = "Y"
            } else {
                fmt.Println("ERROR READING ROOT SEG INFILE")
            }
        }
    }
    para_f2000Exit = func() {
    }
    para_f2100InsertRootSeg = func() {
        cobolCall("CBLTDLI", &ws.FuncCodes.FuncIsrt, &pautbpcb, &ws.PendingAuthSummary, &ws.RootUnqualSsa)
        fmt.Println(" *******************************")
        fmt.Println(" *******************************")
        if strings.TrimRight(pautbpcb.PautPcbStatus, " ") == strings.TrimRight("", " ") {
            fmt.Println("ROOT INSERT SUCCESS    ")
        }
        if strings.TrimRight(pautbpcb.PautPcbStatus, " ") == strings.TrimRight("II", " ") {
            fmt.Println("ROOT SEGMENT ALREADY IN DB")
        }
        if strings.TrimRight(pautbpcb.PautPcbStatus, " ") != strings.TrimRight("", " ") && strings.TrimRight(pautbpcb.PautPcbStatus, " ") != strings.TrimRight("II", " ") {
            fmt.Println("ROOT INSERT FAILED  :", pautbpcb.PautPcbStatus)
            para_f9999Abend()
            if goback { return }
        }
    }
    para_f2100Exit = func() {
    }
    para_f3000ReadChildSegFile = func() {
        cobolGenRead("INFILE2", &ws.Infil2Rec, []int{11, 200}, []bool{true, false}, nil, nil, nil, false, &ws.WsVariables.WsInfil2Status, &cobolIoErr)
        if strings.TrimRight(ws.WsVariables.WsInfil2Status, " ") == strings.TrimRight("", " ") || strings.TrimRight(ws.WsVariables.WsInfil2Status, " ") == strings.TrimRight("00", " ") {
            if cobolIsNumeric(ws.Infil2Rec.RootSegKey) {
                ws.RootQualSsa.QualSsaKeyValue = ws.Infil2Rec.RootSegKey
                para_f3100InsertChildSeg()
                if goback { return }
            }
        } else {
            if strings.TrimRight(ws.WsVariables.WsInfil2Status, " ") == strings.TrimRight("10", " ") {
                ws.WsVariables.EndChildSegFile = "Y"
            } else {
                fmt.Println("ERROR READING CHILD SEG INFILE")
            }
        }
    }
    para_f3000Exit = func() {
    }
    para_f3100InsertChildSeg = func() {
        pautbpcb.PautPcbStatus = ""
        cobolCall("CBLTDLI", &ws.FuncCodes.FuncGu, &pautbpcb, &ws.PendingAuthSummary, &ws.RootQualSsa)
        fmt.Println("***************************")
        fmt.Println("***************************")
        if strings.TrimRight(pautbpcb.PautPcbStatus, " ") == strings.TrimRight("", " ") {
            fmt.Println("GU CALL TO ROOT SEG SUCCESS")
            para_f3200InsertImsCall()
            if goback { return }
            if strings.TrimRight(pautbpcb.PautPcbStatus, " ") != strings.TrimRight("", " ") && strings.TrimRight(pautbpcb.PautPcbStatus, " ") != strings.TrimRight("II", " ") {
                fmt.Println("ROOT GU CALL FAIL:", pautbpcb.PautPcbStatus)
                fmt.Println("KFB AREA IN CHILD:", pautbpcb.PautKeyfb)
                para_f9999Abend()
                if goback { return }
            }
        }
    }
    para_f3100Exit = func() {
    }
    para_f3200InsertImsCall = func() {
        cobolCall("CBLTDLI", &ws.FuncCodes.FuncIsrt, &pautbpcb, &ws.PendingAuthDetails, &ws.ChildUnqualSsa)
        if strings.TrimRight(pautbpcb.PautPcbStatus, " ") == strings.TrimRight("", " ") {
            fmt.Println("CHILD SEGMENT INSERTED SUCCESS")
        }
        if strings.TrimRight(pautbpcb.PautPcbStatus, " ") == strings.TrimRight("II", " ") {
            fmt.Println("CHILD SEGMENT ALREADY IN DB")
        }
        if strings.TrimRight(pautbpcb.PautPcbStatus, " ") != strings.TrimRight("", " ") && strings.TrimRight(pautbpcb.PautPcbStatus, " ") != strings.TrimRight("II", " ") {
            fmt.Println("INSERT CALL FAIL FOR CHILD:", pautbpcb.PautPcbStatus)
            fmt.Println("KFB AREA IN CHILD:", pautbpcb.PautKeyfb)
            para_f9999Abend()
            if goback { return }
        }
    }
    para_f3200Exit = func() {
    }
    para_f4000FileClose = func() {
        fmt.Println("CLOSING THE FILE")
        cobolGenClose("INFILE1", &ws.WsVariables.WsInfil1Status)
        if strings.TrimRight(ws.WsVariables.WsInfil1Status, " ") == strings.TrimRight("", " ") || strings.TrimRight(ws.WsVariables.WsInfil1Status, " ") == strings.TrimRight("00", " ") {
        } else {
            fmt.Println("ERROR IN CLOSING 1ST FILE:", ws.WsVariables.WsInfil1Status)
        }
        cobolGenClose("INFILE2", &ws.WsVariables.WsInfil2Status)
        if strings.TrimRight(ws.WsVariables.WsInfil2Status, " ") == strings.TrimRight("", " ") || strings.TrimRight(ws.WsVariables.WsInfil2Status, " ") == strings.TrimRight("00", " ") {
        } else {
            fmt.Println("ERROR IN CLOSING 2ND FILE:", ws.WsVariables.WsInfil2Status)
        }
    }
    para_f4000Exit = func() {
    }
    para_f9999Abend = func() {
        fmt.Println("IMS LOAD ABENDING ...")
        returnCode = 16
        goback = true; return
    }
    para_f9999Exit = func() {
    }
    para_mainPara()
}

func main() {
    var arg_ioPcbMask string
    var arg_pautbpcb Pautbpcb
    Executar_Paudblod(&arg_ioPcbMask, &arg_pautbpcb)
    fmt.Println("[CERTIFICADO GO] PAUDBLOD OK")
}