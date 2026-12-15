package handler

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type activityExportColumn struct {
	Name         string  `json:"name"`
	DataType     string  `json:"data_type"`
	Nullable     bool    `json:"nullable"`
	DefaultValue *string `json:"default_value"`
	PrimaryKey   bool    `json:"primary_key"`
	Unique       bool    `json:"unique"`
	ForeignKey   string  `json:"foreign_key,omitempty"`
	Index        bool    `json:"index"`
}

type activityExportConstraint struct {
	Name       string `json:"name"`
	Type       string `json:"type"`
	Definition string `json:"definition"`
}

type activityExportIndex struct {
	Name       string `json:"name"`
	Definition string `json:"definition"`
}

type activityExportTable struct {
	Name        string                     `json:"name"`
	RowCount    int64                      `json:"row_count"`
	Columns     []activityExportColumn     `json:"columns"`
	Constraints []activityExportConstraint `json:"constraints"`
	Indexes     []activityExportIndex      `json:"indexes"`
	Data        []map[string]any           `json:"data"`
}

type activityDataExportHandler struct {
	db *gorm.DB
}

func NewActivityDataExportHandler(db *gorm.DB) *activityDataExportHandler {
	return &activityDataExportHandler{db: db}
}

func (h *activityDataExportHandler) Export(c *gin.Context) {
	tableNames := []string{
		"activity_categories",
		"organizing_units",
		"activities",
		"activity",
		"activity_sessions",
		"activity_period",
		"session_target_classes",
		"activity_period_class_allocation",
		"activity_attachments",
		"activity_attachment",
		"activity_approvals",
		"activity_reviewer_assignment",
		"evidence_reviewer_assignments",
		"activity_registration",
		"participations",
		"evidence",
		"evidences",
		"evidence_upload",
		"evidence_review",
		"evidence_reviews",
		"student",
		"student_classes",
		"class",
		"class_advisors",
		"class_year",
		"major",
		"faculty",
		"school_year",
	}

	tables := make([]activityExportTable, 0, len(tableNames))
	for _, tableName := range tableNames {
		var exists int64
		if err := h.db.WithContext(c.Request.Context()).Raw(`
			SELECT COUNT(*) FROM information_schema.tables
			WHERE table_schema='public' AND table_name=?`,
			tableName,
		).Scan(&exists).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Không thể kiểm tra cấu trúc bảng hoạt động"})
			return
		}
		if exists == 0 {
			continue
		}

		table, err := h.exportTable(c, tableName)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Không thể xuất dữ liệu hoạt động"})
			return
		}
		tables = append(tables, table)
	}

	response := gin.H{
		"success":     true,
		"message":     "Xuất cấu trúc và dữ liệu bảng hoạt động thành công",
		"exported_at": time.Now().Format(time.RFC3339),
		"scope":       "activity_module",
		"table_count": len(tables),
		"tables":      tables,
	}

	c.Header("Content-Disposition", `attachment; filename="activity_database_export.json"`)
	c.JSON(http.StatusOK, response)
}

func (h *activityDataExportHandler) exportTable(c *gin.Context, tableName string) (activityExportTable, error) {
	var columnRows []struct {
		Name         string  `gorm:"column:name"`
		DataType     string  `gorm:"column:data_type"`
		Nullable     string  `gorm:"column:is_nullable"`
		DefaultValue *string `gorm:"column:column_default"`
	}
	if err := h.db.WithContext(c.Request.Context()).Raw(`
		SELECT column_name AS name, data_type, is_nullable,
		       column_default
		FROM information_schema.columns
		WHERE table_schema='public' AND table_name=?
		ORDER BY ordinal_position`,
		tableName,
	).Scan(&columnRows).Error; err != nil {
		return activityExportTable{}, err
	}

	var constraintRows []activityExportConstraint
	if err := h.db.WithContext(c.Request.Context()).Raw(`
		SELECT conname AS name,
		       CASE contype
		         WHEN 'p' THEN 'PRIMARY KEY'
		         WHEN 'f' THEN 'FOREIGN KEY'
		         WHEN 'u' THEN 'UNIQUE'
		         WHEN 'c' THEN 'CHECK'
		         ELSE contype::text
		       END AS type,
		       pg_get_constraintdef(oid) AS definition
		FROM pg_constraint
		WHERE connamespace='public'::regnamespace
		  AND conrelid=?::regclass
		ORDER BY contype, conname`,
		tableName,
	).Scan(&constraintRows).Error; err != nil {
		return activityExportTable{}, err
	}

	var indexRows []activityExportIndex
	if err := h.db.WithContext(c.Request.Context()).Raw(`
		SELECT indexname AS name, indexdef AS definition
		FROM pg_indexes
		WHERE schemaname='public' AND tablename=?
		ORDER BY indexname`,
		tableName,
	).Scan(&indexRows).Error; err != nil {
		return activityExportTable{}, err
	}

	primaryColumns := make(map[string]bool)
	uniqueColumns := make(map[string]bool)
	foreignColumns := make(map[string]string)
	indexColumns := make(map[string]bool)
	for _, constraint := range constraintRows {
		definition := strings.ToLower(constraint.Definition)
		switch constraint.Type {
		case "PRIMARY KEY":
			for _, column := range columnRows {
				if strings.Contains(definition, strings.ToLower(column.Name)) {
					primaryColumns[column.Name] = true
				}
			}
		case "UNIQUE":
			for _, column := range columnRows {
				if strings.Contains(definition, strings.ToLower(column.Name)) {
					uniqueColumns[column.Name] = true
				}
			}
		case "FOREIGN KEY":
			for _, column := range columnRows {
				if strings.Contains(definition, strings.ToLower(column.Name)) {
					foreignColumns[column.Name] = constraint.Definition
				}
			}
		}
	}
	for _, index := range indexRows {
		for _, column := range columnRows {
			if strings.Contains(strings.ToLower(index.Definition), strings.ToLower(column.Name)) {
				indexColumns[column.Name] = true
			}
		}
	}

	columns := make([]activityExportColumn, 0, len(columnRows))
	for _, column := range columnRows {
		columns = append(columns, activityExportColumn{
			Name:         column.Name,
			DataType:     column.DataType,
			Nullable:     column.Nullable == "YES",
			DefaultValue: column.DefaultValue,
			PrimaryKey:   primaryColumns[column.Name],
			Unique:       uniqueColumns[column.Name],
			ForeignKey:   foreignColumns[column.Name],
			Index:        indexColumns[column.Name],
		})
	}

	var rowCount int64
	if err := h.db.WithContext(c.Request.Context()).Table(tableName).Count(&rowCount).Error; err != nil {
		return activityExportTable{}, err
	}

	data, err := h.exportRows(c, tableName)
	if err != nil {
		return activityExportTable{}, err
	}

	return activityExportTable{
		Name:        tableName,
		RowCount:    rowCount,
		Columns:     columns,
		Constraints: constraintRows,
		Indexes:     indexRows,
		Data:        data,
	}, nil
}

func (h *activityDataExportHandler) exportRows(c *gin.Context, tableName string) ([]map[string]any, error) {
	query := "SELECT * FROM \"" + strings.ReplaceAll(tableName, `"`, `""`) + "\""
	if tableName == "evidence_upload" {
		query = "SELECT evidence_id, created_by, request_key, filename, mime_type, sha256, object_key, additional_images FROM evidence_upload"
	}
	if tableName == "evidence_upload" || tableName == "evidence" || tableName == "evidences" {
		query = query
	}

	rows, err := h.db.WithContext(c.Request.Context()).Raw(query).Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	columnNames, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	result := make([]map[string]any, 0)
	for rows.Next() {
		values := make([]any, len(columnNames))
		valuePointers := make([]any, len(columnNames))
		for index := range values {
			valuePointers[index] = &values[index]
		}
		if err := rows.Scan(valuePointers...); err != nil {
			return nil, err
		}
		row := make(map[string]any, len(columnNames))
		for index, name := range columnNames {
			row[name] = normalizeExportValue(values[index])
		}
		result = append(result, row)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

func normalizeExportValue(value any) any {
	switch typed := value.(type) {
	case []byte:
		text := strings.TrimSpace(string(typed))
		if json.Valid(typed) {
			var decoded any
			if err := json.Unmarshal(typed, &decoded); err == nil {
				return decoded
			}
		}
		return text
	case time.Time:
		return typed.Format(time.RFC3339)
	case nil:
		return nil
	default:
		return typed
	}
}
