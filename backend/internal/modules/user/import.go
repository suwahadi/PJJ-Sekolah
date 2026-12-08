package user

import (
	"bytes"
	"context"
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"

	"pjj/internal/modules/audit"
	"pjj/internal/platform/access"
	"pjj/internal/platform/config"
	"pjj/internal/platform/fault"
	"pjj/internal/platform/i18n"
	"pjj/internal/platform/sheet"
)

const (
	EntityTeachers    = "teachers"
	EntityStudents    = "students"
	StatusPreviewed   = "previewed"
	StatusCommitting  = "committing"
	StatusCommitted   = "committed"
	StatusFailed      = "failed"
	FormatXLSX        = "xlsx"
	FormatCSV         = "csv"
	columnFullName    = "full_name"
	columnEmail       = "email"
	columnGender      = "gender"
	columnPhone       = "phone"
	genderAliasPrefix = "import.gender."
	columnClass       = "class"
	columnLabelPrefix = "import.column."
)

var (
	errImportEntity      = fault.New(fault.NotFound, "common.not_found")
	errImportUnsupported = fault.New(fault.Invalid, "import.file_unsupported")
	errImportEmpty       = fault.New(fault.Invalid, "import.file_empty")
	errImportTooMany     = fault.New(fault.Invalid, "import.too_many_rows")
	errImportColumn      = fault.New(fault.Invalid, "import.column_missing")
	errImportHasErrors   = fault.New(fault.Conflict, "import.has_errors")
	errImportProcessed   = fault.New(fault.Conflict, "import.already_processed")
	errImportInterrupted = fault.New(fault.Conflict, "import.interrupted")
)

type ImportRow struct {
	Line       int        `json:"line"`
	Identifier string     `json:"identifier"`
	FullName   string     `json:"full_name"`
	Gender     string     `json:"gender"`
	Email      *string    `json:"email,omitempty"`
	Phone      *string    `json:"phone,omitempty"`
	ClassID    *uuid.UUID `json:"class_id,omitempty"`
	ClassName  string     `json:"class_name,omitempty"`
}

type RowError struct {
	Line  int    `json:"line"`
	Field string `json:"field"`
	Code  string `json:"code"`
}

type ImportJob struct {
	ID          uuid.UUID
	Entity      string
	Status      string
	FileName    string
	TotalRows   int
	Rows        []ImportRow
	Errors      []RowError
	FailureCode *string
	CreatedBy   uuid.UUID
	CreatedAt   time.Time
	CommittedAt *time.Time
}

type Template struct {
	FileName    string
	ContentType string
	Body        []byte
}

func entityRole(entity string) (access.Role, bool) {
	switch entity {
	case EntityTeachers:
		return access.RoleTeacher, true
	case EntityStudents:
		return access.RoleStudent, true
	}
	return "", false
}

func importColumns(role access.Role) []string {
	columns := []string{identifierField(role), columnFullName, columnGender, columnEmail}
	if role == access.RoleStudent {
		columns = append(columns, columnClass)
	}
	return append(columns, columnPhone)
}

func columnLabel(key string) string {
	return i18n.T(columnLabelPrefix+key, nil)
}

func normalizeHeader(value string) string {
	return strings.Join(strings.Fields(strings.ToLower(strings.ReplaceAll(value, "_", " "))), " ")
}

func headerIndex(header []string, columns []string) map[string]int {
	index := map[string]int{}
	for position, raw := range header {
		name := normalizeHeader(raw)
		for _, key := range columns {
			if _, seen := index[key]; seen {
				continue
			}
			if name == normalizeHeader(key) || name == normalizeHeader(columnLabel(key)) {
				index[key] = position
			}
		}
	}
	return index
}

func cell(row []string, index map[string]int, key string) string {
	position, ok := index[key]
	if !ok || position >= len(row) {
		return ""
	}
	return row[position]
}

func parseGender(raw string) string {
	value := normalizeHeader(raw)
	if value == "" {
		return ""
	}
	for _, gender := range []string{GenderMale, GenderFemale} {
		for _, alias := range strings.Split(i18n.T(genderAliasPrefix+gender, nil), ",") {
			if value == normalizeHeader(alias) {
				return gender
			}
		}
		if value == gender {
			return gender
		}
	}
	return raw
}

type rowContext struct {
	role       access.Role
	yearID     *uuid.UUID
	classCache map[string]*uuid.UUID
	seen       map[string]int
}

func (s *Service) resolveClass(ctx context.Context, rc *rowContext, name string) *uuid.UUID {
	key := strings.ToLower(name)
	if cached, ok := rc.classCache[key]; ok {
		return cached
	}
	var resolved *uuid.UUID
	if rc.yearID != nil {
		if id, err := s.academic.FindClassID(ctx, *rc.yearID, name); err == nil {
			resolved = &id
		}
	}
	rc.classCache[key] = resolved
	return resolved
}

func (s *Service) validateRow(ctx context.Context, rc *rowContext, line int, raw []string, index map[string]int) (ImportRow, []RowError) {
	in := ProfileInput{
		Identifier: cell(raw, index, identifierField(rc.role)),
		FullName:   cell(raw, index, columnFullName),
		Gender:     parseGender(cell(raw, index, columnGender)),
		Email:      cell(raw, index, columnEmail),
		Phone:      cell(raw, index, columnPhone),
	}
	email, err := normalizeProfile(rc.role, &in)
	var problems []RowError
	if invalid, ok := fault.As(err); ok {
		for field, code := range invalid.Fields {
			problems = append(problems, RowError{Line: line, Field: field, Code: code})
		}
	}
	if in.Identifier != "" {
		if _, duplicate := rc.seen[in.Identifier]; duplicate {
			problems = append(problems, RowError{Line: line, Field: identifierField(rc.role), Code: codeDuplicateInFile})
		}
		rc.seen[in.Identifier] = line
	}
	row := ImportRow{Line: line, Identifier: in.Identifier, FullName: in.FullName, Gender: in.Gender, Email: email}
	if in.Phone != "" {
		phone := in.Phone
		row.Phone = &phone
	}
	if className := cell(raw, index, columnClass); rc.role == access.RoleStudent && className != "" {
		row.ClassName = className
		row.ClassID = s.resolveClass(ctx, rc, className)
		if row.ClassID == nil {
			problems = append(problems, RowError{Line: line, Field: columnClass, Code: codeClassNotFound})
		}
	}
	return row, problems
}

func (s *Service) PreviewImport(ctx context.Context, actor access.Actor, entity, fileName string, data []byte) (ImportJob, error) {
	role, ok := entityRole(entity)
	if !ok {
		return ImportJob{}, errImportEntity
	}
	rows, err := sheet.Read(data)
	switch {
	case errors.Is(err, sheet.ErrEmpty):
		return ImportJob{}, errImportEmpty
	case err != nil:
		return ImportJob{}, errImportUnsupported
	}
	columns := importColumns(role)
	index := headerIndex(rows[0], columns)
	for _, required := range []string{identifierField(role), columnFullName, columnGender} {
		if _, found := index[required]; !found {
			return ImportJob{}, errImportColumn.WithParam("column", columnLabel(required))
		}
	}
	rc := &rowContext{role: role, yearID: s.activeYear(ctx), classCache: map[string]*uuid.UUID{}, seen: map[string]int{}}
	var valid []ImportRow
	var problems []RowError
	total := 0
	for i, raw := range rows[1:] {
		if raw == nil {
			continue
		}
		total++
		if total > config.MaxImportRows {
			return ImportJob{}, errImportTooMany.WithParam("max", config.MaxImportRows)
		}
		row, rowProblems := s.validateRow(ctx, rc, i+2, raw, index)
		if len(rowProblems) > 0 {
			problems = append(problems, rowProblems...)
			continue
		}
		valid = append(valid, row)
	}
	if total == 0 {
		return ImportJob{}, errImportEmpty
	}
	valid, problems, err = s.excludeTaken(ctx, role, valid, problems)
	if err != nil {
		return ImportJob{}, err
	}
	sort.SliceStable(problems, func(a, b int) bool {
		if problems[a].Line != problems[b].Line {
			return problems[a].Line < problems[b].Line
		}
		return problems[a].Field < problems[b].Field
	})
	return s.repo.CreateImport(ctx, entity, truncateName(fileName), total, valid, problems, actor.UserID)
}

func (s *Service) excludeTaken(ctx context.Context, role access.Role, rows []ImportRow, problems []RowError) ([]ImportRow, []RowError, error) {
	if len(rows) == 0 {
		return []ImportRow{}, problems, nil
	}
	identifiers := make([]string, len(rows))
	for i, row := range rows {
		identifiers[i] = row.Identifier
	}
	taken, err := s.repo.TakenIdentifiers(ctx, identifiers)
	if err != nil {
		return nil, nil, err
	}
	kept := make([]ImportRow, 0, len(rows))
	for _, row := range rows {
		if taken[row.Identifier] {
			problems = append(problems, RowError{Line: row.Line, Field: identifierField(role), Code: errIdentifierTaken.Code})
			continue
		}
		kept = append(kept, row)
	}
	return kept, problems, nil
}

func truncateName(name string) string {
	runes := []rune(strings.TrimSpace(name))
	if len(runes) > config.MaxNameLen {
		runes = runes[:config.MaxNameLen]
	}
	return string(runes)
}

func (s *Service) Import(ctx context.Context, id uuid.UUID) (ImportJob, error) {
	return s.repo.Import(ctx, id)
}

func (s *Service) CommitImport(ctx context.Context, id uuid.UUID) (ImportJob, error) {
	job, err := s.repo.Import(ctx, id)
	if err != nil {
		return ImportJob{}, err
	}
	if job.Status != StatusPreviewed {
		return ImportJob{}, errImportProcessed
	}
	if len(job.Errors) > 0 {
		return ImportJob{}, errImportHasErrors
	}
	err = s.db.InTx(ctx, func(ctx context.Context) error {
		marked, err := s.repo.MarkCommitting(ctx, id, s.clock.Now())
		if err != nil {
			return err
		}
		if !marked {
			return errImportProcessed
		}
		return s.jobs.Enqueue(ctx, ImportCommitArgs{ImportID: id}, nil)
	})
	if err != nil {
		return ImportJob{}, err
	}
	return s.repo.Import(ctx, id)
}

type preparedAccount struct {
	row    ImportRow
	hash   string
	sealed *string
}

func (s *Service) RunImport(ctx context.Context, id uuid.UUID) error {
	job, err := s.repo.Import(ctx, id)
	if err != nil {
		return err
	}
	if job.Status != StatusCommitting {
		return nil
	}
	role, ok := entityRole(job.Entity)
	if !ok {
		return s.repo.MarkFailed(ctx, id, errImportEntity.Code)
	}
	prepared := make([]preparedAccount, len(job.Rows))
	for i, row := range job.Rows {
		_, hash, sealed, err := s.newPassword(ctx)
		if err != nil {
			return err
		}
		prepared[i] = preparedAccount{row: row, hash: hash, sealed: sealed}
	}
	actor := access.Actor{UserID: job.CreatedBy, Role: access.RoleAdmin}
	err = s.db.InTx(ctx, func(ctx context.Context) error {
		for _, account := range prepared {
			in := ProfileInput{Identifier: account.row.Identifier, FullName: account.row.FullName, Gender: account.row.Gender, Phone: deref(account.row.Phone)}
			created, err := s.repo.Create(ctx, accountFor(role, in, account.row.Email), account.hash, true, account.sealed)
			if err != nil {
				return err
			}
			if account.row.ClassID != nil {
				if err := s.academic.EnrollStudent(ctx, actor, created.ID, *account.row.ClassID); err != nil {
					return err
				}
			}
		}
		if err := s.repo.MarkCommitted(ctx, id, s.clock.Now()); err != nil {
			return err
		}
		return s.audit.Record(ctx, audit.Entry{
			Actor: actor, Action: auditActionImport, Entity: auditEntityImport, EntityID: id.String(),
			After: map[string]any{"entity": job.Entity, "created": len(prepared), "file_name": job.FileName},
		})
	})
	if domain, ok := fault.As(err); ok {
		return s.repo.MarkFailed(ctx, id, domain.Code)
	}
	return err
}

func (s *Service) RecoverStuckImports(ctx context.Context) (int64, error) {
	return s.repo.FailStuckImports(ctx, s.clock.Now().Add(-config.StuckImportAfter), errImportInterrupted.Code)
}

func (s *Service) PurgeImports(ctx context.Context) (int64, error) {
	return s.repo.DeleteImportsBefore(ctx, s.clock.Now().Add(-config.ImportJobRetention))
}

func (s *Service) ImportTemplate(entity, format string) (Template, error) {
	role, ok := entityRole(entity)
	if !ok {
		return Template{}, errImportEntity
	}
	columns := importColumns(role)
	header := make([]string, len(columns))
	for i, key := range columns {
		header[i] = columnLabel(key)
	}
	var buf bytes.Buffer
	if format == FormatCSV {
		if err := sheet.WriteCSV(&buf, [][]string{header}); err != nil {
			return Template{}, err
		}
		return Template{FileName: entity + ".csv", ContentType: "text/csv; charset=utf-8", Body: buf.Bytes()}, nil
	}
	if err := sheet.WriteXLSX(&buf, [][]string{header}); err != nil {
		return Template{}, err
	}
	return Template{
		FileName:    entity + ".xlsx",
		ContentType: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
		Body:        buf.Bytes(),
	}, nil
}

func deref(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
