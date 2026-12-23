//go:build integration

package tests

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

const (
	reportFileEnv  = "HOOPAGATE_REPORT_FILE"
	reportColorEnv = "HOOPAGATE_REPORT_COLOR"
)

type plain struct {
	question string
	row      string
}

var plainTexts = map[string]plain{
	"TC-G1": {"Какие партии материала получены из плавки П-1157?", ""},
	"TC-G2": {"Из каких партий получен рулон Р-60312?", ""},
	"TC-G3": {"Какие партии получены из плавки П-1157, и каким путём к ним пришли?", ""},
	"TC-E1": {"Какие рабочие центры входят в ККЦ?", ""},
	"TC-E2": {"На каком оборудовании выплавлена партия П-1157?", ""},
	"TC-C1": {"На каком оборудовании прокатаны партии плавки П-1157?", "операция | оборудование"},
	"TC-C2": {"Какие партии прошли через агрегат DC-2 и из каких партий они получены?", "операция | партия"},
}

type outcome struct {
	s       scenario
	got     []string
	elapsed time.Duration
	ok      bool
	err     error // запрос не выполнен: строки не сверялись
}

func (o outcome) diff() (missing, extra []string) {
	for _, r := range o.s.rows {
		if !slices.Contains(o.got, r) {
			missing = append(missing, r)
		}
	}

	for _, r := range o.got {
		if !slices.Contains(o.s.rows, r) {
			extra = append(extra, r)
		}
	}

	return missing, extra
}

func publish(t *testing.T, outcomes []outcome) {
	t.Helper()

	t.Logf("\n%s", report(outcomes, false))

	if path := os.Getenv(reportFileEnv); path != "" {
		text := report(outcomes, os.Getenv(reportColorEnv) != "")
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Errorf("не удалось сохранить отчёт: %v", err)
		}
	}
}

func report(outcomes []outcome, color bool) string {
	paint := func(code, text string) string {
		if !color {
			return text
		}

		return "\033[" + code + "m" + text + "\033[0m"
	}
	green := func(s string) string { return paint("32", s) }
	red := func(s string) string { return paint("31", s) }

	var b strings.Builder

	passed, failed, checked := 0, 0, 0

	var total time.Duration

	for _, o := range outcomes {
		p := plainTexts[o.s.id]
		total += o.elapsed

		fmt.Fprintf(&b, "tests/integration_test.go::%s\n", strings.ReplaceAll(o.s.name(), " ", "_"))
		fmt.Fprintf(&b, "  вопрос: %s\n", p.question)

		switch {
		case o.err != nil:
			failed++
			reason, _, _ := strings.Cut(o.err.Error(), ":")
			fmt.Fprintf(&b, "  ожидалось=%d, ответа нет: %s\n%s\n", len(o.s.rows), reason, red("FAILED"))
		case o.ok:
			passed++
			checked += len(o.s.rows)
			fmt.Fprintf(&b, "  ожидалось=%d, получено=%d (%s): %s\n%s\n",
				len(o.s.rows), len(o.got), ms(o.elapsed), preview(o.got, p.row), green("PASSED"))
		default:
			failed++
			checked += len(o.s.rows)
			missing, extra := o.diff()
			fmt.Fprintf(&b, "  ожидалось=%d, получено=%d: нет в ответе %v, лишнее %v\n%s\n",
				len(o.s.rows), len(o.got), missing, extra, red("FAILED"))
		}
	}

	summary := fmt.Sprintf("%d passed, %d failed, строк ответа сверено: %d, время запросов: %s", passed, failed, checked, ms(total))
	if failed == 0 {
		b.WriteString("\n" + green("====== "+summary+" ======") + "\n")
	} else {
		b.WriteString("\n" + red("====== "+summary+" ======") + "\n")

		if slices.ContainsFunc(outcomes, func(o outcome) bool { return o.err != nil }) {
			b.WriteString("Если запросы не выполнены, проверьте базу: make db или, если контейнер уже создан, container start hoopagate-age.\n")
		}
	}

	return b.String()
}

func ms(d time.Duration) string {
	return fmt.Sprintf("%.1f мс", float64(d.Microseconds())/1000)
}

func preview(items []string, rowKind string) string {
	sorted := slices.Sorted(slices.Values(items))
	for i, s := range sorted {
		sorted[i] = strings.ReplaceAll(s, "|", " | ")
	}

	limit := 4
	if rowKind != "" {
		limit = 2
	}

	text := strings.Join(sorted, "; ")

	if len(sorted) > limit {
		text = strings.Join(sorted[:limit], "; ") + fmt.Sprintf("; … ещё %d", len(sorted)-limit)
	}

	if rowKind != "" {
		text = "(" + rowKind + ") " + text
	}

	return text
}
