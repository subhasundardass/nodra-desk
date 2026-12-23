package httptransport

import "net/http"

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /api/v1/auth/login", s.login)
	mux.HandleFunc("GET /api/v1/auth/me", s.currentSession)
	mux.HandleFunc("GET /api/v1/auth/sessions", s.listSessions)
	mux.HandleFunc("DELETE /api/v1/auth/sessions/{id}", s.revokeSession)
	mux.HandleFunc("POST /api/v1/auth/logout", s.logout)
	mux.HandleFunc("POST /api/v1/auth/change-password", s.changePassword)
	mux.HandleFunc("PUT /api/v1/auth/profile", s.updateProfile)

	mux.HandleFunc("GET /api/v1/admin/users", s.listAdminUsers)
	mux.HandleFunc("POST /api/v1/admin/users", s.createAdminUser)
	mux.HandleFunc("PUT /api/v1/admin/users/{id}", s.updateAdminUser)
	mux.HandleFunc("GET /api/v1/admin/roles", s.listAdminRoles)
	mux.HandleFunc("POST /api/v1/admin/roles", s.createAdminRole)
	mux.HandleFunc("PUT /api/v1/admin/roles/{name}", s.updateAdminRole)
	mux.HandleFunc("DELETE /api/v1/admin/roles/{name}", s.deleteAdminRole)

	mux.HandleFunc("GET /api/v1/background-jobs", s.listBackgroundJobs)
	mux.HandleFunc("POST /api/v1/background-jobs", s.enqueueBackgroundJob)
	mux.HandleFunc("GET /api/v1/background-jobs/{id}", s.getBackgroundJob)
	mux.HandleFunc("POST /api/v1/background-jobs/{id}/cancel", s.cancelBackgroundJob)
	mux.HandleFunc("POST /api/v1/background-schedules", s.createBackgroundSchedule)
	mux.HandleFunc("DELETE /api/v1/background-schedules/{id}", s.cancelBackgroundSchedule)

	mux.HandleFunc("GET /api/v1/meta/doctypes", s.listDocTypes)
	mux.HandleFunc("GET /api/v1/meta/doctypes/catalog", s.listDocTypeCatalog)
	mux.HandleFunc("POST /api/v1/meta/doctypes/publish", s.publishDocType)
	mux.HandleFunc("GET /api/v1/meta/doctypes/{name}", s.getDocType)
	mux.HandleFunc("POST /api/v1/meta/doctypes/validate", s.validateDocType)
	mux.HandleFunc("POST /api/v1/meta/doctypes/{name}/migration-plan", s.planDocTypeMigration)

	mux.HandleFunc("GET /api/v1/links/{doctype}", s.searchLinks)
	mux.HandleFunc("POST /api/v1/files", s.uploadFile)
	mux.HandleFunc("GET /api/v1/files/{name}", s.downloadFile)
	mux.HandleFunc("DELETE /api/v1/files/{name}", s.deleteFile)
	mux.HandleFunc("GET /api/v1/documents/{doctype}", s.listDocuments)
	mux.HandleFunc("GET /api/v1/documents/{doctype}/{name}", s.getDocument)
	mux.HandleFunc("POST /api/v1/documents/{doctype}", s.createDocument)
	mux.HandleFunc("PUT /api/v1/documents/{doctype}/{name}", s.updateDocument)
	mux.HandleFunc("DELETE /api/v1/documents/{doctype}/{name}", s.deleteDocument)
	mux.HandleFunc("POST /api/v1/methods/{method}", s.callMethod)
	mux.HandleFunc("POST /api/v1/documents/{doctype}/{name}/submit", s.submitDocument)
	mux.HandleFunc("POST /api/v1/documents/{doctype}/{name}/cancel", s.cancelDocument)
	return s.securityHeaders(s.requestLog(s.loginRateLimit(s.authenticate(mux))))
}
