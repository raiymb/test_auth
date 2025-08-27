package handlers

import (
	"net/http"

	"test_auth/internal/models"
	"test_auth/internal/service"

	"github.com/gorilla/mux"
	"github.com/sirupsen/logrus"
)

type TableHandler struct {
	tableService *service.TableService
}

func NewTableHandler(tableService *service.TableService) *TableHandler {
	return &TableHandler{
		tableService: tableService,
	}
}

// CreateTable godoc
// @Summary Create a new table
// @Description Create a new dynamic table with specified table ID
// @Tags tables
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param table body models.CreateTableRequest true "Table creation data"
// @Success 201 {object} models.SuccessResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 401 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /tables [post]
func (h *TableHandler) CreateTable(w http.ResponseWriter, r *http.Request) {
	var req models.CreateTableRequest
	if err := parseJSONBody(r, &req); err != nil {
		writeErrorResponse(w, http.StatusBadRequest, "Invalid JSON format")
		return
	}

	if req.TableID == "" {
		writeErrorResponse(w, http.StatusBadRequest, "table_id is required")
		return
	}

	if err := h.tableService.CreateTable(&req); err != nil {
		logrus.WithError(err).Error("Failed to create table")
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to create table")
		return
	}

	writeSuccessResponse(w, http.StatusCreated, "Table created successfully",
		map[string]string{"table_id": req.TableID})
}

// CreateRow godoc
// @Summary Create a new row in table
// @Description Add a new row to the specified table
// @Tags tables
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param table_id path string true "Table ID"
// @Param row body models.CreateRowRequest true "Row data"
// @Success 201 {object} models.TableRow
// @Failure 400 {object} models.ErrorResponse
// @Failure 401 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /tables/{table_id}/rows [post]
func (h *TableHandler) CreateRow(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	tableID := vars["table_id"]

	if tableID == "" {
		writeErrorResponse(w, http.StatusBadRequest, "Table ID is required")
		return
	}

	var req models.CreateRowRequest
	if err := parseJSONBody(r, &req); err != nil {
		writeErrorResponse(w, http.StatusBadRequest, "Invalid JSON format")
		return
	}

	if req.Data == nil || len(req.Data) == 0 {
		writeErrorResponse(w, http.StatusBadRequest, "data is required")
		return
	}

	row, err := h.tableService.CreateRow(tableID, &req)
	if err != nil {
		logrus.WithError(err).Error("Failed to create row")
		if err.Error() == "row already exists" {
			writeErrorResponse(w, http.StatusConflict, err.Error())
			return
		}
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to create row")
		return
	}

	writeJSONResponse(w, http.StatusCreated, row)
}

// GetRows godoc
// @Summary Get all rows from a table
// @Description Retrieve all rows from a dynamic table
// @Tags tables
// @Produce json
// @Security BearerAuth
// @Param table_id path string true "Table ID"
// @Success 200 {array} models.TableRow
// @Failure 400 {object} models.ErrorResponse
// @Failure 401 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /tables/{table_id}/rows [get]
func (h *TableHandler) GetRows(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	tableID := vars["table_id"]

	if tableID == "" {
		writeErrorResponse(w, http.StatusBadRequest, "Table ID is required")
		return
	}

	rows, err := h.tableService.GetRows(tableID)
	if err != nil {
		logrus.WithError(err).Error("Failed to get rows")
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to get rows")
		return
	}

	writeJSONResponse(w, http.StatusOK, rows)
}

// UpdateRow godoc
// @Summary Update a row in table
// @Description Update an existing row in the specified table
// @Tags tables
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param table_id path string true "Table ID"
// @Param row_id path string true "Row ID"
// @Param row body models.UpdateRowRequest true "Updated row data"
// @Success 200 {object} models.TableRow
// @Failure 400 {object} models.ErrorResponse
// @Failure 401 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /tables/{table_id}/rows/{row_id} [put]
func (h *TableHandler) UpdateRow(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	tableID := vars["table_id"]
	rowID := vars["row_id"]

	if tableID == "" {
		writeErrorResponse(w, http.StatusBadRequest, "Table ID is required")
		return
	}

	if rowID == "" {
		writeErrorResponse(w, http.StatusBadRequest, "Row ID is required")
		return
	}

	var req models.UpdateRowRequest
	if err := parseJSONBody(r, &req); err != nil {
		writeErrorResponse(w, http.StatusBadRequest, "Invalid JSON format")
		return
	}

	if req.Data == nil || len(req.Data) == 0 {
		writeErrorResponse(w, http.StatusBadRequest, "data is required")
		return
	}

	row, err := h.tableService.UpdateRow(tableID, rowID, &req)
	if err != nil {
		logrus.WithError(err).Error("Failed to update row")
		if err.Error() == "row not found" {
			writeErrorResponse(w, http.StatusNotFound, "Row not found")
			return
		}
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to update row")
		return
	}

	writeJSONResponse(w, http.StatusOK, row)
}

// DeleteRow godoc
// @Summary Delete a row from table
// @Description Delete an existing row from the specified table
// @Tags tables
// @Security BearerAuth
// @Param table_id path string true "Table ID"
// @Param row_id path string true "Row ID"
// @Success 200 {object} models.SuccessResponse
// @Failure 400 {object} models.ErrorResponse
// @Failure 401 {object} models.ErrorResponse
// @Failure 404 {object} models.ErrorResponse
// @Failure 500 {object} models.ErrorResponse
// @Router /tables/{table_id}/rows/{row_id} [delete]
func (h *TableHandler) DeleteRow(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	tableID := vars["table_id"]
	rowID := vars["row_id"]

	if tableID == "" {
		writeErrorResponse(w, http.StatusBadRequest, "Table ID is required")
		return
	}

	if rowID == "" {
		writeErrorResponse(w, http.StatusBadRequest, "Row ID is required")
		return
	}

	if err := h.tableService.DeleteRow(tableID, rowID); err != nil {
		logrus.WithError(err).Error("Failed to delete row")
		if err.Error() == "row not found" {
			writeErrorResponse(w, http.StatusNotFound, "Row not found")
			return
		}
		writeErrorResponse(w, http.StatusInternalServerError, "Failed to delete row")
		return
	}

	writeSuccessResponse(w, http.StatusOK, "Row deleted successfully", nil)
}
