package service

import (
	"context"
	"fmt"
	"time"

	"test_auth/internal/models"
	"test_auth/internal/repository"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

type TableService struct {
	tableRepo *repository.TableRepository
}

func NewTableService(tableRepo *repository.TableRepository) *TableService {
	return &TableService{
		tableRepo: tableRepo,
	}
}

func (s *TableService) CreateTable(req *models.CreateTableRequest) error {
	if req.TableID == "" {
		return fmt.Errorf("table_id is required")
	}

	if len(req.TableID) < 3 || len(req.TableID) > 50 {
		return fmt.Errorf("table_id must be between 3 and 50 characters")
	}

	logrus.WithField("table_id", req.TableID).Info("Table created successfully (metadata)")
	return nil
}

func (s *TableService) CreateRow(tableID string, req *models.CreateRowRequest) (*models.TableRow, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if tableID == "" {
		return nil, fmt.Errorf("table_id is required")
	}

	if req.Data == nil || len(req.Data) == 0 {
		return nil, fmt.Errorf("data is required")
	}

	if err := s.validateRowData(req.Data); err != nil {
		return nil, fmt.Errorf("invalid row data: %w", err)
	}

	rowID := uuid.New().String()

	exists, err := s.tableRepo.RowExists(ctx, tableID, rowID)
	if err != nil {
		logrus.WithError(err).Error("Failed to check row existence")
		return nil, fmt.Errorf("failed to validate row: %w", err)
	}
	if exists {
		return nil, fmt.Errorf("row already exists")
	}

	tableRow := &models.TableRow{
		TableID: tableID,
		RowID:   rowID,
		Data:    req.Data,
	}

	if err := s.tableRepo.CreateRow(ctx, tableRow); err != nil {
		logrus.WithError(err).Error("Failed to create row")
		return nil, fmt.Errorf("failed to create row: %w", err)
	}

	logrus.WithFields(logrus.Fields{
		"table_id": tableID,
		"row_id":   rowID,
	}).Info("Row created successfully")

	return tableRow, nil
}

func (s *TableService) GetRows(tableID string) ([]models.TableRow, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if tableID == "" {
		return nil, fmt.Errorf("table_id is required")
	}

	rows, err := s.tableRepo.GetRows(ctx, tableID)
	if err != nil {
		logrus.WithError(err).Error("Failed to get rows")
		return nil, fmt.Errorf("failed to get rows: %w", err)
	}

	return rows, nil
}

func (s *TableService) UpdateRow(tableID, rowID string, req *models.UpdateRowRequest) (*models.TableRow, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if tableID == "" {
		return nil, fmt.Errorf("table_id is required")
	}
	if rowID == "" {
		return nil, fmt.Errorf("row_id is required")
	}
	if req.Data == nil || len(req.Data) == 0 {
		return nil, fmt.Errorf("data is required")
	}

	if err := s.validateRowData(req.Data); err != nil {
		return nil, fmt.Errorf("invalid row data: %w", err)
	}

	exists, err := s.tableRepo.RowExists(ctx, tableID, rowID)
	if err != nil {
		logrus.WithError(err).Error("Failed to check row existence")
		return nil, fmt.Errorf("failed to validate row: %w", err)
	}
	if !exists {
		return nil, fmt.Errorf("row not found")
	}

	if err := s.tableRepo.UpdateRow(ctx, tableID, rowID, req.Data); err != nil {
		logrus.WithError(err).Error("Failed to update row")
		return nil, fmt.Errorf("failed to update row: %w", err)
	}

	updatedRow, err := s.tableRepo.GetRow(ctx, tableID, rowID)
	if err != nil {
		logrus.WithError(err).Error("Failed to get updated row")
		return nil, fmt.Errorf("failed to get updated row: %w", err)
	}

	logrus.WithFields(logrus.Fields{
		"table_id": tableID,
		"row_id":   rowID,
	}).Info("Row updated successfully")

	return updatedRow, nil
}

func (s *TableService) DeleteRow(tableID, rowID string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if tableID == "" {
		return fmt.Errorf("table_id is required")
	}
	if rowID == "" {
		return fmt.Errorf("row_id is required")
	}

	exists, err := s.tableRepo.RowExists(ctx, tableID, rowID)
	if err != nil {
		logrus.WithError(err).Error("Failed to check row existence")
		return fmt.Errorf("failed to validate row: %w", err)
	}
	if !exists {
		return fmt.Errorf("row not found")
	}

	if err := s.tableRepo.DeleteRow(ctx, tableID, rowID); err != nil {
		logrus.WithError(err).Error("Failed to delete row")
		return fmt.Errorf("failed to delete row: %w", err)
	}

	logrus.WithFields(logrus.Fields{
		"table_id": tableID,
		"row_id":   rowID,
	}).Info("Row deleted successfully")

	return nil
}

func (s *TableService) validateRowData(data map[string]interface{}) error {
	if data == nil || len(data) == 0 {
		return fmt.Errorf("data cannot be empty")
	}

	if len(data) > 100 {
		return fmt.Errorf("too many fields in row data (max 100)")
	}

	for key, value := range data {
		if len(key) == 0 {
			return fmt.Errorf("field name cannot be empty")
		}
		if len(key) > 100 {
			return fmt.Errorf("field name too long (max 100 characters): %s", key)
		}
		if str, ok := value.(string); ok && len(str) > 10000 {
			return fmt.Errorf("field value too large (max 10000 characters): %s", key)
		}
	}

	return nil
}
