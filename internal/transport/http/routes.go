package httptransport

import (
	"net/http"
)

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	// Public routes.
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /api/v1/auth/login", s.login)

	// Protected authentication routes.
	mux.HandleFunc("POST /api/v1/auth/change-password", s.changePassword)

	// Protected application routes.
	mux.HandleFunc("GET /api/v1/jobs", s.listJobs)
	mux.HandleFunc("POST /api/v1/jobs", s.createJob)
	mux.HandleFunc("GET /api/v1/jobs/{id}", s.getJob)
	mux.HandleFunc("POST /api/v1/jobs/{id}/cancel", s.cancelJob)

	mux.HandleFunc("GET /api/v1/meta/doctypes", s.listDocTypes)
	mux.HandleFunc("GET /api/v1/meta/doctypes/{name}", s.getDocType)
	mux.HandleFunc("POST /api/v1/meta/doctypes/validate", s.validateDocType)
	mux.HandleFunc("POST /api/v1/meta/doctypes/{name}/migration-plan", s.planDocTypeMigration)

	// Saved report definitions and metadata-driven execution.
	mux.HandleFunc("GET /api/v1/reports", s.listReports)
	mux.HandleFunc("POST /api/v1/reports", s.saveReport)
	mux.HandleFunc("GET /api/v1/reports/{name}", s.getSavedReport)
	mux.HandleFunc("PUT /api/v1/reports/{name}", s.saveReport)
	mux.HandleFunc("DELETE /api/v1/reports/{name}", s.deleteReport)
	mux.HandleFunc("POST /api/v1/reports/{name}/execute", s.runSavedReport)
	// Ad-hoc query execution remains available for report previews.
	mux.HandleFunc("POST /api/v1/reports/{doctype}/run", s.runReport)
	mux.HandleFunc("POST /api/v1/reports/{doctype}/export", s.exportReportCSV)

	// Generic document routes.
	mux.HandleFunc("GET /api/v1/documents/{doctype}", s.listDocuments)
	mux.HandleFunc("GET /api/v1/documents/{doctype}/{name}", s.getDocument)
	mux.HandleFunc("POST /api/v1/documents/{doctype}", s.createDocument)
	mux.HandleFunc("PUT /api/v1/documents/{doctype}/{name}", s.updateDocument)
	mux.HandleFunc("DELETE /api/v1/documents/{doctype}/{name}", s.deleteDocument)

	mux.HandleFunc("POST /api/v1/methods/{method}", s.callMethod)

	//
	mux.HandleFunc("POST /api/v1/documents/{doctype}/{name}/submit", s.submitDocument)
	mux.HandleFunc("POST /api/v1/documents/{doctype}/{name}/cancel", s.cancelDocument)
	mux.HandleFunc("POST /api/v1/documents/{doctype}/{name}/transitions/{action}", s.transitionDocument)

	// Permission administration is restricted to Administrator / System Manager.
	mux.HandleFunc("GET /api/v1/admin/permissions/roles", s.listPermissionRoles)
	mux.HandleFunc("GET /api/v1/admin/permissions/roles/{role}", s.getRolePermissions)
	mux.HandleFunc("PUT /api/v1/admin/permissions/roles/{role}", s.saveRolePermissions)
	mux.HandleFunc("GET /api/v1/admin/permissions/workflows/{doctype}", s.getWorkflowPermissions)
	mux.HandleFunc("PUT /api/v1/admin/permissions/workflows/{doctype}", s.saveWorkflowPermissions)

	return s.requestLog(s.authenticate(mux))
}
