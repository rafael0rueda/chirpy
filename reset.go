package main

import "net/http"

func (cfg *apiConfig) handlerReset(w http.ResponseWriter, r *http.Request) {
	if cfg.platform != "dev" {
		writeText(w, http.StatusForbidden, "Reset not allowed", "text/plain")
		return
	}

	err := cfg.database.Reset(r.Context())
	if err != nil {
		writeText(w, http.StatusInternalServerError, "Fail to reset the database: "+err.Error(), "text/plain")
		return
	}

	cfg.fileserverHits.Store(0)
	writeText(w, http.StatusOK, "Hits reset to 0", "text/plain")
}
