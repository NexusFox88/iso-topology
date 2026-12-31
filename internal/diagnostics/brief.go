package diagnostics

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	model "github.com/NexusFox88/iso-topology/internal/model"
)

// A brief lives only during extraction. Keep byte ranges and hashes, not
// private prose, in a portable project. Offsets always refer to the same input.
type BriefEvidence struct {
	Start    int    `json:"start"`
	End      int    `json:"end"`
	Digest   string `json:"sha256"`
	From     string `json:"from"`
	To       string `json:"to"`
	Index    int    `json:"edge"`
	Inferred bool   `json:"omitted_from_inventory,omitempty"`
}
type BriefAudit struct {
	Bytes      int             `json:"bytes"`
	Inventory  string          `json:"inventory_before_sha256"`
	Clauses    []BriefClause   `json:"clauses"`
	Digest     string          `json:"sha256"`
	Spans      []BriefEvidence `json:"spans,omitempty"`
	Unresolved []string        `json:"unresolved,omitempty"`
}

type mention struct {
	start, end int
	role       string
}

func wordLetter(r rune) bool { return unicode.Is(unicode.Latin, r) || unicode.IsDigit(r) || r == '_' }
func mentions(brief string, nodes []RequirementNode) []mention {
	var out []mention
	for i := 0; i < len(brief); {
		prev, _ := utf8.DecodeLastRuneInString(brief[:i])
		first, w := utf8.DecodeRuneInString(brief[i:])
		best := mention{start: i, end: i}
		for _, n := range nodes {
			names := []string{n.Label}
			names = append(names, n.Aliases...)
			if n.Label == "" {
				names[0] = n.ID
			}
			if j := strings.IndexAny(n.Label, "（("); j > 0 {
				names = append(names, strings.TrimSpace(n.Label[:j]))
			}
			for _, name := range names {
				end := i + len(name)
				if name == "" || end > len(brief) || end < best.end || !strings.EqualFold(brief[i:end], name) {
					continue
				}
				last, _ := utf8.DecodeLastRuneInString(name)
				next, _ := utf8.DecodeRuneInString(brief[end:])
				if wordLetter(prev) && wordLetter(first) || wordLetter(last) && wordLetter(next) {
					continue
				}
				if end == best.end && best.role != n.ID {
					best.role = ""
					continue
				}
				best = mention{i, end, n.ID}
			}
		}
		if best.end > i {
			out = append(out, best)
			i = best.end
		} else {
			i += w
		}
	}
	return out
}

var directVerb = regexp.MustCompile(`(?i)^(?:[,，]\s*)?(?:(?:then|and then)\s+|再|然后|接着|最后)?(?:→|->|=>|到|至|发往|发给|发到|把数据发到|发送到|分发给|读取|读写|发送给|写入|投递到|调用|访问|连接到|连接|转发到|to|calls?|sends? (?:data |requests? |messages? )?to|reads? from|connects? to|forwards? to|writes? to|publishes? to|targets?)$`)
var uncertain = regexp.MustCompile(`(?i)(?:\b(?:no|not|never|may|optional|if|unless|remove|disconnect|delete|either|or|without|except|avoid|only if|mustn't|don't)\b|不要|不得|不能|禁止|断开|移除|删掉|删除|不再|没有|无需|可选|可能|如果|假如|是否|或是|或者|改为|改成|而非|只允许|禁止|未确认|不应|不允许|不直接|不经过|\b(?:instead|replace|possibly|can|could|might|through|via|shouldn't|won't|can't)\b)`)

// Keep prepositions paired with the verb following their object. For
// example "X 从 Y 读取" describes the caller, while "X 从 Y 收到" describes
// a receiver. Only the unambiguous forms are repair evidence.
var protocolTransfer = regexp.MustCompile(`(?i)^(?:在分组外|在组外|外部)?[，,]?\s*(?:经|通过|使用|over\s+)?\s*(https?|grpc|mqtt|tcp|udp|tls|amqp|websocket|ssh|sftp)\s*(?:到|至|连接到|to|→|->)$`)
var payloadTransfer = regexp.MustCompile(`(?i)^(?:把[^，、。；,;！？?!]{1,18}(?:发给|发往|发送到)|(?:发送?|返回|回|传递)\s*[\p{L}\p{N}_ -]{1,24}\s*给|(?:returns?|reports?|routes?|submits?|sends?|delivers?|passes?) (?:[\p{L}\p{N}_-]+ ){0,3}to)$`)
var objectSend = regexp.MustCompile(`^\s*(?:发送|发出|发起|发\s|投递|提交|传送|写入|推送|转发)`)
var objectRead = regexp.MustCompile(`^\s*(?:读取|查询|拉取|下载|读)`)
var eventHandoff = regexp.MustCompile(`(?i)^\s*(?:(?:发(?:送)?|发布|投递|写入)[^，。；、,;]{0,30}(?:消息|事件|任务|通知|记录))?\s*[,，]\s*$`)
var consuming = regexp.MustCompile(`(?i)^\s*(?:订阅|消费|接收|收取|consumes?\b|subscribes?\b|receives?\b)`)
var publishTo = regexp.MustCompile(`(?i)^(?:向|给|(?:publishes?|sends?|enqueues?) (?:a |an )?(?:events?|messages?|jobs?) to)$`)
var moreObjects = regexp.MustCompile(`^[^，,；;、]*[，,、]\s*(向|给|从)$`)

func transfer(gap string) bool {
	gap = strings.TrimSpace(gap)
	return directVerb.MatchString(gap) || protocolTransfer.MatchString(gap) || payloadTransfer.MatchString(gap)
}

var pathBreak = regexp.MustCompile(`[。.!?！？;；\n]`)

func digestText(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }

// AuditBrief re-reads mentions in the original order, independently of the
// agent's edge list. Only unambiguous adjacent transfer verbs license a patch.
// Unrecognized grammar stays with the author, never a guessed repair.
func AuditBrief(text string, q *Requirements, removed ...RequirementEdge) BriefAudit {
	raw, _ := json.Marshal(q)
	a := BriefAudit{Digest: digestText(text), Bytes: len(text), Inventory: digestText(string(raw))}
	refs := mentions(text, q.Nodes)
	var lists [][]mention
	offset := 0
	ownership := membership(q.Nodes)
	breaks := append(pathBreak.FindAllStringIndex(text, -1), []int{len(text), len(text)})
	clauses := make([][]mention, len(breaks))
	remaining := refs
	for i, end := range breaks {
		n := 0
		for n < len(remaining) && remaining[n].end <= end[0] {
			n++
		}
		clause := remaining[:n]
		for len(clause) > 0 && clause[0].start < offset {
			clause = clause[1:]
		}
		clauses[i] = clause
		if len(clause) > 1 && ownership.groups[clause[0].role] && !uncertain.MatchString(text[offset:end[0]]) {
			id := clause[0].role
			for _, member := range listedMembers(text, end[0], clause) {
				if ownership.listed[id] == nil {
					ownership.listed[id] = map[string]bool{}
				}
				ownership.listed[id][member.role] = true
			}
		}
		remaining = remaining[n:]
		offset = end[1]
	}
	offset = 0
	for i, end := range breaks {
		line := text[offset:end[0]]
		base := offset
		offset = end[1]
		if strings.TrimSpace(line) == "" {
			continue
		}
		local := clauses[i]
		segment := BriefClause{Start: base, End: end[0], Digest: digestText(line)}
		for _, m := range local {
			segment.Roles = append(segment.Roles, m.role)
		}
		if len(local) > 0 {
			ownership.check(&a, text, base, end[0], local)
			a.auditClause(text, base, end[0], local, q, &lists, removed)
		}
		a.Clauses = append(a.Clauses, segment)
	}
	a.checkPayloadLabels(text, q.Edges)
	for _, match := range amount.FindAllStringSubmatch(text, -1) {
		count, _ := strconv.Atoi(match[1])
		n := 0
		if strings.Contains(match[2], "节点") || strings.Contains(strings.ToLower(match[2]), "node") {
			n = len(q.Nodes)
		} else {
			for _, e := range q.Edges {
				if e.Kind == "" || e.Kind == "direct" {
					n++
				}
			}
		}
		if count != n {
			a.Unresolved = append(a.Unresolved, fmt.Sprintf("count mismatch: %s, inventory has %d", match[0], n))
		}
	}
	return a
}

// Clauses also account for prose without an independently recognized hop.
// They are provenance, not claims that every sentence was understood.
type BriefClause struct {
	Start  int      `json:"start"`
	End    int      `json:"end"`
	Digest string   `json:"sha256"`
	Roles  []string `json:"roles,omitempty"`
}

// A language switch can delimit a literal payload, as in “发 daily rollup 给”.
// Flag a translated verb prefixed to that exact payload. Do not translate,
// rewrite the inventory, or invent names for unspecified connections.
var literalPayload = regexp.MustCompile(`(?:发送|发|返回|回|传递|提交|传输|投递)\s+([A-Za-z][A-Za-z0-9 _./-]*?)\s*(?:给|[，,。；;]|$)`)
var prefixedVerb = regexp.MustCompile(`(?i)^(?:sends?|returns?|submits?|forwards?|delivers?|passes?)\s+(.+)$`)

func (a *BriefAudit) checkPayloadLabels(text string, edges []RequirementEdge) {
	literals := map[string]string{}
	for _, match := range literalPayload.FindAllStringSubmatch(text, -1) {
		literals[strings.ToLower(match[1])] = match[1]
	}
	if len(literals) == 0 {
		return
	}
	for _, edge := range edges {
		label := strings.TrimSpace(edge.Label)
		if label == "" || edge.Kind != "" && edge.Kind != "direct" || strings.Contains(text, label) {
			continue
		}
		if pair := prefixedVerb.FindStringSubmatch(label); pair != nil {
			if name, ok := literals[strings.ToLower(pair[1])]; ok {
				a.Unresolved = append(a.Unresolved, fmt.Sprintf("check label %s → %s: preserve the literal payload %q without adding a verb", edge.From, edge.To, name))
			}
		}
	}
}

var amount = regexp.MustCompile(`(?i)(?:^|[ ，,。])([0-9]+)\s*(个节点|条线|条连线|nodes?\b|edges?\b|links?\b)`)
var enumeration = regexp.MustCompile(`(?i)^\s*(?:,|、|和|及|,?\s*and|与|&)\s*$`)
var fan = regexp.MustCompile(`(?i)^\s*(?:分发给|发送给|转发到|到|sends? to |calls? |routes? to )\s*(?:前|the first )([一二三四五六七八九]|[0-9]+|one|two|three|four|five|six|seven|eight|nine)(?:个|项|\b)`)
var missingTarget = regexp.MustCompile(`(?i)^\s*(?:->|→|=>|calls?\b|sends? to\b|writes? to\b|连接到|发送给|发给|转发到|给它|调用它|发往它|写入它)`)
var via = regexp.MustCompile(`(?i)(?:\b(?:through|via)\b|必须经过|经由)`)

func (a *BriefAudit) auditClause(text string, start, end int, refs []mention, q *Requirements, lists *[][]mention, removed []RequirementEdge) {
	line := text[start:end]
	bad := func(l, r int, why string) {
		a.Unresolved = append(a.Unresolved, fmt.Sprintf("%s at bytes %d..%d", why, l, r))
	}
	link := func(l, r mention, lo, hi int) {
		if l.role == "" || r.role == "" {
			bad(lo, hi, "ambiguous role")
			return
		}
		if l.role == r.role {
			return
		}
		var indices []int
		excluded := false
		for j, e := range q.Edges {
			if model.EdgeEndpointBase(e.From) != l.role || model.EdgeEndpointBase(e.To) != r.role {
				continue
			}
			if e.Kind == "direct" || e.Kind == "" {
				indices = append(indices, j)
			} else {
				excluded = true
			}
		}
		for _, old := range removed {
			if model.EdgeEndpointBase(old.From) == l.role && model.EdgeEndpointBase(old.To) == r.role {
				return
			}
		}
		if uncertain.MatchString(line) {
			if !excluded && (!via.MatchString(line) || len(indices) == 0) {
				bad(lo, hi, "conditional or excluded link, specify optional/forbid or clarify")
			}
			return
		}
		if excluded {
			return
		}
		inferred := len(indices) == 0
		if inferred {
			indices = []int{len(q.Edges)}
			edge := RequirementEdge{From: l.role, To: r.role}
			if l.end < r.start {
				gap := strings.TrimSpace(text[l.end:r.start])
				if protocol := protocolTransfer.FindStringSubmatch(gap); protocol != nil {
					edge.Label = protocol[1]
				}
			}
			q.Edges = append(q.Edges, edge)
		}
		for _, j := range indices {
			e := q.Edges[j]
			if e.Label != "" && !strings.Contains(line, e.Label) {
				continue
			}
			if len(indices) > 1 {
				if e.Label == "" {
					continue
				}
				unique := true
				for _, k := range indices {
					if j != k && strings.Contains(q.Edges[k].Label, e.Label) {
						unique = false
					}
				}
				if !unique {
					continue
				}
			}
			left, right := lo, hi
			if e.Label != "" && !strings.Contains(text[lo:hi], e.Label) {
				left, right = min(start, lo), max(end, hi)
			}
			a.Spans = append(a.Spans, BriefEvidence{left, right, digestText(text[left:right]), e.From, e.To, j, inferred})
		}
	}
	var subject *mention
	for i := 0; i < len(refs); i++ {
		l := refs[i]
		limit := end
		if i+1 < len(refs) {
			limit = refs[i+1].start
		}
		gap := text[l.end:limit]
		if f := fan.FindStringSubmatch(gap); f != nil {
			n, _ := strconv.Atoi(f[1])
			for k, v := range strings.Fields("one two three four five six seven eight nine") {
				if f[1] == v || f[1] == string([]rune("一二三四五六七八九")[k]) {
					n = k + 1
				}
			}
			if len(*lists) == 0 || n < 1 || len((*lists)[len(*lists)-1]) < n {
				bad(l.start, limit, "insufficient enumerated recipients")
				continue
			}
			list := (*lists)[len(*lists)-1]
			for _, v := range list[:n] {
				link(l, v, list[0].start, limit)
			}
			continue
		}
		if missingTarget.MatchString(gap) && (i+1 == len(refs) || !transfer(gap)) {
			bad(l.start, limit, "unresolved destination")
			continue
		}
		if i+1 == len(refs) {
			break
		}
		r := refs[i+1]
		tail := end
		if i+2 < len(refs) {
			tail = refs[i+2].start
		}
		predicate := text[r.end:tail]
		// A producer, named channel, then an explicit consumer describe
		// payload delivery. A reverse-only declaration must be clarified,
		// never silently converted into a second (request) flow.
		if i > 0 && publishTo.MatchString(strings.TrimSpace(text[refs[i-1].end:l.start])) &&
			eventHandoff.MatchString(gap) && consuming.MatchString(predicate) {
			backwards, forward := false, false
			for _, e := range q.Edges {
				if e.Kind != "" && e.Kind != "direct" {
					continue
				}
				backwards = backwards || e.From == r.role && e.To == l.role
				forward = forward || e.From == l.role && e.To == r.role
			}
			if backwards && !forward {
				bad(l.start, tail, fmt.Sprintf("consumer direction: show message delivery %s → %s, not a reverse request. Correct the inventory and seal again", l.role, r.role))
			} else {
				link(l, r, l.start, tail)
			}
			continue
		}
		prep := strings.TrimSpace(gap)
		actor := l
		if m := moreObjects.FindStringSubmatch(prep); m != nil && subject != nil {
			actor = *subject
			prep = m[1]
		}
		subject = nil
		if ((prep == "给" || prep == "向") && objectSend.MatchString(predicate)) || (prep == "从" && objectRead.MatchString(predicate)) {
			link(actor, r, actor.start, tail)
			subject = &actor
			continue
		}
		if enumeration.MatchString(gap) {
			if len(*lists) == 0 || (*lists)[len(*lists)-1][len((*lists)[len(*lists)-1])-1] != l {
				*lists = append(*lists, []mention{l})
			}
			idx := len(*lists) - 1
			(*lists)[idx] = append((*lists)[idx], r)
		}
		if !transfer(gap) {
			continue
		}
		link(l, r, l.start, r.end)
		for j := i + 2; j < len(refs) && enumeration.MatchString(text[refs[j-1].end:refs[j].start]); j++ {
			// A conjunction can introduce a new subject, not another
			// target (e.g. "A calls B and C calls D").
			tailEnd := end
			if j+1 < len(refs) {
				tailEnd = refs[j+1].start
			}
			after := text[refs[j].end:tailEnd]
			if strings.TrimSpace(after) != "" && !enumeration.MatchString(after) {
				// A new clause may start with an unknown verb. Never
				// promote its subject to a recipient of the previous one.
				break
			}
			link(l, refs[j], l.start, refs[j].end)
		}
	}
}

// Inspect disconnected chains without asserting a particular business model.
// A terminal on its own, cycles and unrelated systems do not imply a missing
// edge. Only the explicitly identified relay roles warrant a warning.
func RelayNotices(flows []FlowSummary, relays []string) []RequirementFinding {
	var notices []RequirementFinding
	for _, f := range flows {
		for _, id := range relays {
			if id != "" && slices.Contains(f.Terminals, id) {
				notices = append(notices, RequirementFinding{"relay_without_output", id, fmt.Sprintf("Confirm this relay is an intended sink in flow %q", f.Flow)})
			}
		}
	}
	return notices
}

var membershipList = regexp.MustCompile(`(?i)^\s*(?:里有|包含|包括|内有|下有|contains?|includes?|consists of)\s*[:：]?\s*$`)
var layerName = regexp.MustCompile(`(?i)(?:层|区|域|组|tier|layer|zone|group)$`)

// Separate declared members from the subject of a new action after a comma.
// An inline link alone never implies co-location across a boundary.
func listedMembers(text string, end int, refs []mention) []mention {
	if len(refs) < 2 || !membershipList.MatchString(text[refs[0].end:refs[1].start]) {
		return nil
	}
	j := 2
	for ; j < len(refs); j++ {
		sep := text[refs[j-1].end:refs[j].start]
		if !enumeration.MatchString(sep) {
			break
		}
		if strings.ContainsAny(sep, ",，") {
			next := end
			if j+1 < len(refs) {
				next = refs[j+1].start
			}
			if strings.TrimSpace(text[refs[j].end:next]) != "" && !enumeration.MatchString(text[refs[j].end:next]) {
				break
			}
		}
	}
	return refs[1:j]
}

type membershipAudit struct {
	parent map[string]string
	groups map[string]bool
	listed map[string]map[string]bool
}

func membership(nodes []RequirementNode) membershipAudit {
	m := membershipAudit{map[string]string{}, map[string]bool{}, map[string]map[string]bool{}}
	for _, n := range nodes {
		m.parent[n.ID] = n.Parent
		if n.Parent != "" {
			m.groups[n.Parent] = true
		}
	}
	return m
}

// Do not silently move nodes. Check explicit member lists, and flag an
// inline endpoint attributed to another tier whose own list excludes it.
func (m membershipAudit) check(a *BriefAudit, text string, start, end int, refs []mention) {
	if len(refs) < 2 || uncertain.MatchString(text[start:end]) {
		return
	}
	group := refs[0]
	if !m.groups[group.role] {
		return
	}
	check := func(node mention) {
		if node.role != "" && node.role != group.role && m.parent[node.role] != group.role {
			a.Unresolved = append(a.Unresolved, fmt.Sprintf("verify group %q at bytes %d..%d: check whether %q should be here instead of %q", group.role, group.start, node.end, node.role, m.parent[node.role]))
		}
	}
	for _, member := range listedMembers(text, end, refs) {
		check(member)
	}
	if len(refs) < 3 || strings.TrimSpace(text[start:group.start]) != "" || !layerName.MatchString(text[group.start:group.end]) {
		return
	}
	src, dst := refs[1], refs[2]
	if strings.Trim(text[group.end:src.start], " \t:：") != "" || !protocolTransfer.MatchString(strings.TrimSpace(text[src.end:dst.start])) {
		return
	}
	check(src)
	if members := m.listed[m.parent[dst.role]]; len(members) > 0 && !members[dst.role] && !m.groups[dst.role] {
		check(dst)
	}
}
