package http

import (
	"context"
	"html/template"
	"log"
	"net/http"

	"github.com/google/uuid"

	"labms/internal/domain"
)

// reportService is the slice of the report service the transport layer uses.
type reportService interface {
	Build(ctx context.Context, orderID uuid.UUID) (*domain.Report, error)
}

func (s *Server) handleGetReport(w http.ResponseWriter, r *http.Request) {
	id, err := pathUUID(r, "id")
	if err != nil {
		writeError(w, err)
		return
	}
	rep, err := s.deps.Reports.Build(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, rep)
}

func (s *Server) handleGetReportHTML(w http.ResponseWriter, r *http.Request) {
	id, err := pathUUID(r, "id")
	if err != nil {
		writeError(w, err)
		return
	}
	rep, err := s.deps.Reports.Build(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := reportTmpl.Execute(w, rep); err != nil {
		log.Printf("transport: render report html: %v", err)
	}
}

var reportTmpl = template.Must(template.New("report").Funcs(template.FuncMap{
	"abnormal": domain.IsAbnormal,
}).Parse(reportHTML))

const reportHTML = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>Lab Report {{.Order.Accession}}</title>
<style>
  body { font-family: -apple-system, Segoe UI, Roboto, Arial, sans-serif; color: #1b2330; margin: 32px; }
  h1 { font-size: 20px; margin: 0; }
  .muted { color: #5a6675; }
  .hdr { display: flex; justify-content: space-between; border-bottom: 2px solid #1f6feb; padding-bottom: 12px; margin-bottom: 16px; }
  .grid { display: grid; grid-template-columns: 1fr 1fr; gap: 4px 24px; margin-bottom: 16px; font-size: 14px; }
  table { width: 100%; border-collapse: collapse; font-size: 14px; }
  th, td { text-align: left; padding: 7px 8px; border-bottom: 1px solid #dce1e8; }
  th { color: #5a6675; font-weight: 600; border-bottom: 2px solid #dce1e8; }
  tr.abn td { background: #fdecea; }
  .flag { font-weight: 700; }
  .flag.abn { color: #c8362f; }
  .summary { margin-top: 16px; font-size: 14px; }
  .pill { display:inline-block; padding:2px 8px; border-radius:999px; background:#eef1f6; font-size:12px; }
  .pill.warn { background:#fdecea; color:#c8362f; }
  @media print { body { margin: 0; } .noprint { display:none; } }
</style>
</head>
<body>
  <div class="hdr">
    <div>
      <h1>Laboratory Report</h1>
      <div class="muted">Accession {{.Order.Accession}} · Status: {{.Order.Status}}</div>
    </div>
    <div class="muted">Generated {{.GeneratedAt.Format "2006-01-02 15:04 UTC"}}</div>
  </div>

  <div class="grid">
    <div><strong>Patient:</strong> {{.Patient.LastName}}, {{.Patient.FirstName}}</div>
    <div><strong>MRN:</strong> {{.Patient.MRN}}</div>
    <div><strong>Sex:</strong> {{.Patient.Sex}}</div>
    <div><strong>Date of birth:</strong> {{if .Patient.DateOfBirth}}{{.Patient.DateOfBirth}}{{else}}—{{end}}</div>
    <div><strong>Age at order:</strong> {{.AgeTextAtOrder}}</div>
    <div><strong>Ordered:</strong> {{.Order.OrderedAt.Format "2006-01-02 15:04"}}</div>
    {{if .Order.OrderingProvider}}<div><strong>Provider:</strong> {{.Order.OrderingProvider}}</div>{{end}}
  </div>

  <table>
    <thead>
      <tr><th>Code</th><th>Test</th><th>Result</th><th>Unit</th><th>Reference</th><th>Flag</th></tr>
    </thead>
    <tbody>
    {{range .Lines}}
      <tr {{if abnormal .Flag}}class="abn"{{end}}>
        <td>{{.TestCode}}</td>
        <td>{{.TestName}}</td>
        <td>{{if .Resulted}}{{.Value}}{{else}}<span class="muted">pending</span>{{end}}</td>
        <td>{{if .Unit}}{{.Unit}}{{end}}</td>
        <td class="muted">{{.ReferenceText}}</td>
        <td class="flag {{if abnormal .Flag}}abn{{end}}">{{if .Resulted}}{{.FlagLabel}}{{end}}</td>
      </tr>
      {{if .Comment}}<tr><td></td><td colspan="5" class="muted">↳ {{.Comment}}</td></tr>{{end}}
    {{end}}
    </tbody>
  </table>

  <div class="summary">
    <span class="pill">{{.ResultedCount}} / {{.TotalCount}} resulted</span>
    {{if gt .AbnormalCount 0}}<span class="pill warn">{{.AbnormalCount}} abnormal</span>{{else}}<span class="pill">no abnormal flags</span>{{end}}
  </div>

  <p class="muted noprint" style="margin-top:24px;font-size:12px;">
    Lab Management System v1 — values are flagged against sex/age-specific reference ranges in effect at the time of result entry.
  </p>
</body>
</html>`
