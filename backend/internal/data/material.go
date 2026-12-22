package data

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/bishop9910/hm-lesson/backend/internal/biz"
)

// materialRepo 资料库仓储。
type materialRepo struct {
	db *gorm.DB
}

// NewMaterialRepo 构造资料库仓储。
func NewMaterialRepo(db *gorm.DB) biz.MaterialRepo {
	return &materialRepo{db: db}
}

const materialSelect = `
SELECT m.id, m.category_id, m.title, m.description, COALESCE(m.grade,'') AS grade,
       m.status, m.file_ids, m.published_at, m.created_by, m.created_at, m.updated_at,
       c.name AS category_name, c.code AS category_code
FROM materials m
JOIN material_categories c ON c.id = m.category_id`

type materialRow struct {
	ID           string
	CategoryID   string
	Title        string
	Description  string
	Grade        string
	Status       string
	FileIDs      []byte
	PublishedAt  sql.NullTime
	CreatedBy    string
	CreatedAt    time.Time
	UpdatedAt    time.Time
	CategoryName string
	CategoryCode string
}

func (r materialRow) toBiz() biz.Material {
	material := biz.Material{
		ID:           r.ID,
		CategoryID:   r.CategoryID,
		Title:        r.Title,
		Description:  r.Description,
		Grade:        r.Grade,
		Status:       r.Status,
		CreatedBy:    r.CreatedBy,
		CreatedAt:    r.CreatedAt,
		UpdatedAt:    r.UpdatedAt,
		CategoryName: r.CategoryName,
		CategoryCode: r.CategoryCode,
	}
	if r.PublishedAt.Valid {
		t := r.PublishedAt.Time
		material.PublishedAt = &t
	}
	material.Files = decodeMaterialFiles(r.FileIDs)
	return material
}

func decodeMaterialFiles(raw []byte) []biz.MaterialFile {
	if len(raw) == 0 {
		return nil
	}
	var files []biz.MaterialFile
	if err := json.Unmarshal(raw, &files); err != nil {
		return nil
	}
	return files
}

func encodeMaterialFiles(files []biz.MaterialFile) any {
	if len(files) == 0 {
		return nil
	}
	payload, err := json.Marshal(files)
	if err != nil {
		return nil
	}
	// MySQL 5.7 的 JSON 列不接受 binary 字符集，必须传字符串。
	return string(payload)
}

func (r *materialRepo) EnsureCategories(ctx context.Context, defaults []biz.MaterialCategory) (int, error) {
	created := 0
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Exec("INSERT IGNORE INTO settings (key_name, value_json) VALUES ('material_categories_initialized', 'true')")
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			defaults = nil
		}
		defaults = append(defaults, biz.MaterialCategory{
			Code: biz.CategoryUncategorized, Name: biz.UncategorizedName, Sort: 10000,
		})
		var err error
		created, err = (&materialRepo{db: tx}).seedCategories(ctx, defaults)
		return err
	})
	return created, err
}

func (r *materialRepo) seedCategories(ctx context.Context, defaults []biz.MaterialCategory) (int, error) {
	created := 0
	for _, item := range defaults {
		result := r.db.WithContext(ctx).Exec(
			`INSERT IGNORE INTO material_categories (id, code, name, sort, created_at, updated_at)
			 VALUES (?, ?, ?, ?, NOW(3), NOW(3))`,
			biz.NewID(), item.Code, item.Name, item.Sort,
		)
		if result.Error != nil {
			return created, result.Error
		}
		if result.RowsAffected > 0 {
			created++
		}
		var categoryID string
		if err := r.db.WithContext(ctx).Raw(
			`SELECT id FROM material_categories WHERE code = ?`, item.Code,
		).Scan(&categoryID).Error; err != nil {
			return created, err
		}
		if categoryID == "" {
			continue
		}
		for _, group := range biz.MaterialGroups {
			visible := 0
			if item.Visibility[group] {
				visible = 1
			}
			if err := r.db.WithContext(ctx).Exec(
				`INSERT IGNORE INTO material_visibility (category_id, group_code, visible) VALUES (?, ?, ?)`,
				categoryID, group, visible,
			).Error; err != nil {
				return created, err
			}
		}
	}
	return created, nil
}

type categoryRow struct {
	ID         string
	Code       string
	Name       string
	Sort       int
	Materials  int
	Published  int
	Visibility sql.NullString
}

func (r *materialRepo) ListCategories(ctx context.Context) ([]biz.MaterialCategory, error) {
	var rows []categoryRow
	err := r.db.WithContext(ctx).Raw(`
SELECT c.id, c.code, c.name, c.sort,
       (SELECT COUNT(*) FROM materials m WHERE m.category_id = c.id) AS materials,
       (SELECT COUNT(*) FROM materials m WHERE m.category_id = c.id AND m.status = 'published') AS published,
       (SELECT GROUP_CONCAT(CONCAT(v.group_code, ':', v.visible)) FROM material_visibility v WHERE v.category_id = c.id) AS visibility
FROM material_categories c
ORDER BY c.sort, c.code`).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	categories := make([]biz.MaterialCategory, 0, len(rows))
	for _, row := range rows {
		categories = append(categories, biz.MaterialCategory{
			ID:         row.ID,
			Code:       row.Code,
			Name:       row.Name,
			Sort:       row.Sort,
			Materials:  row.Materials,
			Published:  row.Published,
			Visibility: parseVisibility(row.Visibility.String),
		})
	}
	return categories, nil
}

func parseVisibility(raw string) map[string]bool {
	visibility := make(map[string]bool, len(biz.MaterialGroups))
	for _, group := range biz.MaterialGroups {
		visibility[group] = false
	}
	for _, pair := range strings.Split(raw, ",") {
		parts := strings.SplitN(pair, ":", 2)
		if len(parts) != 2 {
			continue
		}
		visibility[parts[0]] = parts[1] == "1"
	}
	return visibility
}

func (r *materialRepo) categoryByID(ctx context.Context, id string) (*biz.MaterialCategory, error) {
	var rows []categoryRow
	err := r.db.WithContext(ctx).Raw(`
SELECT c.id, c.code, c.name, c.sort, 0 AS materials, 0 AS published,
       (SELECT GROUP_CONCAT(CONCAT(v.group_code, ':', v.visible)) FROM material_visibility v WHERE v.category_id = c.id) AS visibility
FROM material_categories c WHERE c.id = ?`, id).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, biz.ErrMaterialCategoryNotFound
	}
	row := rows[0]
	return &biz.MaterialCategory{
		ID:         row.ID,
		Code:       row.Code,
		Name:       row.Name,
		Sort:       row.Sort,
		Visibility: parseVisibility(row.Visibility.String),
	}, nil
}

// 分类是低频字典。对初始化标记加行锁，串行校验名称和写入，包含空表首次新增的情形。
func lockCategories(tx *gorm.DB) error {
	var key string
	if err := tx.Raw("SELECT key_name FROM settings WHERE key_name = 'material_categories_initialized' FOR UPDATE").Row().Scan(&key); err != nil {
		return err
	}
	return nil
}

func (r *materialRepo) SaveCategory(ctx context.Context, item biz.MaterialCategory, create bool, actorID string) (*biz.MaterialCategory, error) {
	var saved *biz.MaterialCategory
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockCategories(tx); err != nil {
			return err
		}
		var count int
		if err := tx.Raw("SELECT COUNT(*) FROM material_categories WHERE name = ? AND id <> ?", item.Name, item.ID).Row().Scan(&count); err != nil {
			return err
		}
		if count > 0 {
			return biz.ErrMaterialCategoryExists
		}
		repo := &materialRepo{db: tx}
		var before *biz.MaterialCategory
		var err error
		action := "material_category.update"
		if create {
			action = "material_category.create"
			err = tx.Exec("INSERT INTO material_categories (id, code, name, sort) VALUES (?, ?, ?, ?)", item.ID, item.Code, item.Name, item.Sort).Error
			if err != nil && isDuplicate(err) {
				return biz.ErrMaterialCategoryExists
			}
		} else {
			before, err = repo.categoryByID(ctx, item.ID)
			if err != nil {
				return err
			}
			if before.Code == biz.CategoryUncategorized {
				return biz.ErrMaterialCategoryProtected
			}
			err = tx.Exec("UPDATE material_categories SET name = ?, sort = ? WHERE id = ?", item.Name, item.Sort, item.ID).Error
		}
		if err != nil {
			return err
		}
		if item.Visibility != nil {
			saved, err = repo.writeCategoryVisibility(ctx, item.ID, item.Visibility)
		} else {
			saved, err = repo.categoryByID(ctx, item.ID)
		}
		if err != nil {
			return err
		}
		return recordCategoryAudit(ctx, tx, actorID, action, item.ID, before, saved)
	})
	return saved, err
}

func (r *materialRepo) DeleteCategory(ctx context.Context, id, actorID string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockCategories(tx); err != nil {
			return err
		}
		// 锁定外键父行，防止检查后又创建引用该分类的资料。
		var locked string
		err := tx.Raw("SELECT id FROM material_categories WHERE id = ? FOR UPDATE", id).Row().Scan(&locked)
		if err == sql.ErrNoRows {
			return biz.ErrMaterialCategoryNotFound
		}
		if err != nil {
			return err
		}
		var fallback string
		if err := tx.Raw("SELECT id FROM material_categories WHERE code = ? FOR UPDATE", biz.CategoryUncategorized).Row().Scan(&fallback); err != nil {
			return err
		}
		if locked == fallback {
			return biz.ErrMaterialCategoryProtected
		}
		// 锁定待移动的资料，和单份资料的范围更新串行执行。
		var ids []string
		if err := tx.Raw("SELECT id FROM materials WHERE category_id = ? FOR UPDATE", locked).Scan(&ids).Error; err != nil {
			return err
		}
		before, err := (&materialRepo{db: tx}).categoryByID(ctx, id)
		if err != nil {
			return err
		}
		before.Materials = len(ids)
		if len(ids) > 0 {
			if err := preserveCategoryGroups(tx, locked, before.VisibleGroups()); err != nil {
				return err
			}
			if err := tx.Exec("UPDATE materials SET category_id = ? WHERE category_id = ?", fallback, locked).Error; err != nil {
				return err
			}
		}
		if err := tx.Exec("DELETE FROM material_visibility WHERE category_id = ?", id).Error; err != nil {
			return err
		}
		if err := tx.Exec("DELETE FROM material_categories WHERE id = ?", id).Error; err != nil {
			return err
		}
		return recordCategoryAudit(ctx, tx, actorID, "material_category.delete", id, before, nil)
	})
}

// 调用方已锁定分类和所有关联资料。仅为原来使用分类默认范围的资料补充分组。
func preserveCategoryGroups(tx *gorm.DB, categoryID string, groups []string) error {
	if len(groups) == 0 {
		return nil
	}
	var ids []string
	if err := tx.Raw(`SELECT m.id FROM materials m WHERE m.category_id = ?
		AND NOT EXISTS (SELECT 1 FROM material_audiences a WHERE a.material_id = m.id)`, categoryID).Scan(&ids).Error; err != nil {
		return err
	}
	for len(ids) > 0 {
		size := min(100, len(ids))
		values := make([]string, 0, size*len(groups))
		args := make([]any, 0, size*len(groups)*3)
		for _, id := range ids[:size] {
			for _, group := range groups {
				values = append(values, "(?, ?, 'group', ?, NOW(3))")
				args = append(args, biz.NewID(), id, group)
			}
		}
		if err := tx.Exec("INSERT INTO material_audiences (id,material_id,audience_type,audience_value,created_at) VALUES "+strings.Join(values, ","), args...).Error; err != nil {
			return err
		}
		ids = ids[size:]
	}
	return nil
}

func recordCategoryAudit(ctx context.Context, tx *gorm.DB, actorID, action, id string, before, after *biz.MaterialCategory) error {
	summary := func(item *biz.MaterialCategory) string {
		if item == nil {
			return ""
		}
		raw, _ := json.Marshal(item)
		return string(raw)
	}
	return (&OpsRepo{db: tx}).RecordAudit(ctx, biz.AuditEntry{
		ID: biz.NewID(), ActorType: "staff", ActorID: actorID, Action: action, TargetType: "material_category", TargetID: id,
		BeforeSummary: summary(before), AfterSummary: summary(after),
	})
}

func (r *materialRepo) SetCategoryVisibility(ctx context.Context, categoryID string, visibility map[string]bool) (*biz.MaterialCategory, error) {
	var saved *biz.MaterialCategory
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockCategories(tx); err != nil {
			return err
		}
		var err error
		saved, err = (&materialRepo{db: tx}).writeCategoryVisibility(ctx, categoryID, visibility)
		return err
	})
	return saved, err
}

func (r *materialRepo) writeCategoryVisibility(ctx context.Context, categoryID string, visibility map[string]bool) (*biz.MaterialCategory, error) {
	item, err := r.categoryByID(ctx, categoryID)
	if err != nil {
		return nil, err
	}
	if item.Code == biz.CategoryUncategorized {
		return nil, biz.ErrMaterialCategoryProtected
	}
	for _, group := range biz.MaterialGroups {
		visible := 0
		if visibility[group] {
			visible = 1
		}
		if err := r.db.WithContext(ctx).Exec(
			`INSERT INTO material_visibility (category_id, group_code, visible) VALUES (?, ?, ?)
			 ON DUPLICATE KEY UPDATE visible = VALUES(visible)`,
			categoryID, group, visible,
		).Error; err != nil {
			return nil, err
		}
	}
	return r.categoryByID(ctx, categoryID)
}

func (r *materialRepo) ListMaterials(ctx context.Context, filter biz.MaterialFilter) ([]biz.Material, error) {
	query := materialSelect + ` WHERE 1 = 1`
	args := make([]any, 0, 3)
	if filter.CategoryID != "" {
		query += ` AND m.category_id = ?`
		args = append(args, filter.CategoryID)
	}
	if filter.Status != "" {
		query += ` AND m.status = ?`
		args = append(args, filter.Status)
	}
	if q := strings.TrimSpace(filter.Query); q != "" {
		query += ` AND (m.title LIKE ? OR m.description LIKE ?)`
		like := "%" + q + "%"
		args = append(args, like, like)
	}
	query += ` ORDER BY c.sort, m.published_at DESC, m.created_at DESC LIMIT 300`
	var rows []materialRow
	if err := r.db.WithContext(ctx).Raw(query, args...).Scan(&rows).Error; err != nil {
		return nil, err
	}
	materials := make([]biz.Material, 0, len(rows))
	for _, row := range rows {
		materials = append(materials, row.toBiz())
	}
	return materials, nil
}

func (r *materialRepo) GetMaterial(ctx context.Context, id string) (*biz.Material, error) {
	var rows []materialRow
	if err := r.db.WithContext(ctx).Raw(materialSelect+` WHERE m.id = ?`, id).Scan(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, biz.ErrMaterialNotFound
	}
	material := rows[0].toBiz()
	return &material, nil
}

func (r *materialRepo) CreateMaterial(ctx context.Context, material *biz.Material) (*biz.Material, error) {
	err := r.db.WithContext(ctx).Exec(
		`INSERT INTO materials (id, category_id, title, description, grade, status, file_ids, created_by, created_at, updated_at)
		 VALUES (?, ?, ?, ?, NULLIF(?, ''), ?, ?, ?, NOW(3), NOW(3))`,
		material.ID, material.CategoryID, material.Title, material.Description, material.Grade,
		material.Status, encodeMaterialFiles(material.Files), material.CreatedBy,
	).Error
	if err != nil {
		if isFKViolation(err) {
			return nil, biz.ErrMaterialCategoryNotFound
		}
		return nil, err
	}
	return r.GetMaterial(ctx, material.ID)
}

func (r *materialRepo) UpdateMaterial(ctx context.Context, material *biz.Material) (*biz.Material, error) {
	result := r.db.WithContext(ctx).Exec(
		`UPDATE materials SET category_id = ?, title = ?, description = ?, grade = NULLIF(?, ''),
		        file_ids = ?, updated_at = NOW(3)
		 WHERE id = ? AND (status <> 'published' OR ? > 0)`,
		material.CategoryID, material.Title, material.Description, material.Grade,
		encodeMaterialFiles(material.Files), material.ID, len(material.Files),
	)
	if result.Error != nil {
		if isFKViolation(result.Error) {
			return nil, biz.ErrMaterialCategoryNotFound
		}
		return nil, result.Error
	}
	current, err := r.GetMaterial(ctx, material.ID)
	if err == nil && result.RowsAffected == 0 && current.Status == biz.MaterialPublished && len(material.Files) == 0 {
		return nil, biz.ErrMaterialNoFiles
	}
	return current, err
}

func (r *materialRepo) SetMaterialStatus(ctx context.Context, id, status string) (*biz.Material, error) {
	var result *gorm.DB
	if status == biz.MaterialPublished {
		result = r.db.WithContext(ctx).Exec(
			`UPDATE materials SET status = ?, published_at = NOW(3), updated_at = NOW(3)
			 WHERE id = ? AND JSON_TYPE(file_ids)='ARRAY' AND JSON_LENGTH(file_ids)>0`,
			status, id,
		)
	} else {
		result = r.db.WithContext(ctx).Exec(
			`UPDATE materials SET status = ?, updated_at = NOW(3) WHERE id = ?`,
			status, id,
		)
	}
	if result.Error != nil {
		return nil, result.Error
	}
	current, err := r.GetMaterial(ctx, id)
	if err == nil && status == biz.MaterialPublished && result.RowsAffected == 0 && current.Status != biz.MaterialPublished {
		return nil, biz.ErrMaterialNoFiles
	}
	return current, err
}

func (r *materialRepo) DeleteMaterial(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var count int
		if err := tx.Raw(`SELECT COUNT(*) FROM materials WHERE id = ?`, id).Scan(&count).Error; err != nil {
			return err
		}
		if count == 0 {
			return biz.ErrMaterialNotFound
		}
		if err := tx.Exec(`DELETE FROM material_download_logs WHERE material_id = ?`, id).Error; err != nil {
			return err
		}
		return tx.Exec(`DELETE FROM materials WHERE id = ?`, id).Error
	})
}

func (r *materialRepo) ListAudiences(ctx context.Context, materialID string) ([]biz.MaterialAudience, error) {
	rows, err := r.db.WithContext(ctx).Raw(
		`SELECT audience_type, audience_value FROM material_audiences WHERE material_id = ? ORDER BY audience_type, audience_value`,
		materialID).Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]biz.MaterialAudience, 0, 8)
	for rows.Next() {
		var a biz.MaterialAudience
		if err := rows.Scan(&a.Type, &a.Value); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (r *materialRepo) SetAudiences(ctx context.Context, materialID string, audiences []biz.MaterialAudience) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var locked string
		err := tx.Raw("SELECT id FROM materials WHERE id = ? FOR UPDATE", materialID).Row().Scan(&locked)
		if err == sql.ErrNoRows {
			return biz.ErrMaterialNotFound
		}
		if err != nil {
			return err
		}
		if err := tx.Exec(`DELETE FROM material_audiences WHERE material_id = ?`, materialID).Error; err != nil {
			return err
		}
		for _, a := range audiences {
			if err := tx.Exec(
				`INSERT INTO material_audiences (id, material_id, audience_type, audience_value, created_at)
				 VALUES (?, ?, ?, ?, NOW(3))`,
				biz.NewID(), materialID, a.Type, a.Value).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// portalMaterialSelect 只保留「已发布 + 该家长某个在读学员可见」的资料：
// 配了 material_audiences 的资料按「同类型 OR、跨类型 AND」命中（group/course/grade/student）；
// 未配的按分类矩阵 material_visibility 回退，保持旧行为。
const portalMaterialSelect = `
SELECT m.id, m.category_id, m.title, m.description, COALESCE(m.grade,'') AS grade,
       m.status, m.file_ids, m.published_at, m.created_by, m.created_at, m.updated_at,
       c.name AS category_name, c.code AS category_code,
       COALESCE((SELECT GROUP_CONCAT(DISTINCT v.group_code) FROM material_visibility v
                 WHERE v.category_id = m.category_id AND v.visible = 1), '') AS visible_groups
FROM materials m
JOIN material_categories c ON c.id = m.category_id
WHERE m.status = 'published'
  AND EXISTS (
    SELECT 1 FROM student_guardians sg
    JOIN guardians g ON g.id = sg.guardian_id AND g.status = 'active'
    JOIN students s ON s.id = sg.student_id AND s.status = 'active' AND s.archived_at IS NULL
    WHERE sg.guardian_id = ?
      AND (
        CASE WHEN EXISTS (SELECT 1 FROM material_audiences a WHERE a.material_id = m.id) THEN
          (SELECT COUNT(DISTINCT a0.audience_type) FROM material_audiences a0 WHERE a0.material_id = m.id)
          =
          (SELECT COUNT(DISTINCT a.audience_type) FROM material_audiences a
           WHERE a.material_id = m.id AND (
             (a.audience_type = 'group' AND a.audience_value = s.group_code)
             OR (a.audience_type = 'grade' AND a.audience_value = s.grade)
             OR (a.audience_type = 'student' AND a.audience_value = s.id)
             OR (a.audience_type = 'course' AND EXISTS (
               SELECT 1 FROM student_tags st
               WHERE st.student_id = s.id AND st.dimension = 'course' AND st.value = a.audience_value))
           ))
        ELSE
          EXISTS (SELECT 1 FROM material_visibility v2
                  WHERE v2.category_id = m.category_id AND v2.visible = 1 AND v2.group_code = s.group_code)
        END
      )
  )`

type portalMaterialRow struct {
	ID            string
	CategoryID    string
	Title         string
	Description   string
	Grade         string
	Status        string
	FileIDs       []byte
	PublishedAt   sql.NullTime
	CreatedBy     string
	CreatedAt     time.Time
	UpdatedAt     time.Time
	CategoryName  string
	CategoryCode  string
	VisibleGroups sql.NullString
}

func (r portalMaterialRow) toBiz() biz.Material {
	material := biz.Material{
		ID:            r.ID,
		CategoryID:    r.CategoryID,
		Title:         r.Title,
		Description:   r.Description,
		Grade:         r.Grade,
		Status:        r.Status,
		CreatedBy:     r.CreatedBy,
		CreatedAt:     r.CreatedAt,
		UpdatedAt:     r.UpdatedAt,
		CategoryName:  r.CategoryName,
		CategoryCode:  r.CategoryCode,
		VisibleGroups: splitGroups(r.VisibleGroups.String),
	}
	if r.PublishedAt.Valid {
		t := r.PublishedAt.Time
		material.PublishedAt = &t
	}
	material.Files = decodeMaterialFiles(r.FileIDs)
	return material
}

func (r *materialRepo) PortalMaterials(ctx context.Context, guardianID string) ([]biz.Material, error) {
	var rows []portalMaterialRow
	err := r.db.WithContext(ctx).Raw(portalMaterialSelect+`
 ORDER BY c.sort, m.published_at DESC`, guardianID).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	materials := make([]biz.Material, 0, len(rows))
	for _, row := range rows {
		materials = append(materials, row.toBiz())
	}
	return materials, nil
}

func splitGroups(raw string) []string {
	if raw == "" {
		return nil
	}
	return strings.Split(raw, ",")
}

func (r *materialRepo) PortalMaterial(ctx context.Context, guardianID, materialID string) (*biz.Material, error) {
	var rows []portalMaterialRow
	err := r.db.WithContext(ctx).Raw(portalMaterialSelect+` AND m.id = ?`, guardianID, materialID).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		// 不可见与不存在返回同一个错误，避免家长枚举资料。
		return nil, biz.ErrMaterialNotFound
	}
	material := rows[0].toBiz()
	return &material, nil
}

func (r *materialRepo) RecordDownload(ctx context.Context, log *biz.MaterialDownloadLog) error {
	return r.db.WithContext(ctx).Exec(
		`INSERT INTO material_download_logs (id, material_id, file_id, guardian_id, student_id, ip, created_at)
		 VALUES (?, ?, ?, ?, NULLIF(?, ''), ?, NOW(3))`,
		log.ID, log.MaterialID, log.FileID, log.GuardianID, log.StudentID, log.IP,
	).Error
}

func (r *materialRepo) ListDownloadLogs(ctx context.Context, materialID string, limit int) ([]biz.MaterialDownloadLog, error) {
	query := `
SELECT d.id, d.material_id, m.title AS material_name, d.file_id, d.guardian_id,
       COALESCE(g.name,'') AS guardian_name, COALESCE(g.phone,'') AS guardian_phone,
       COALESCE(s.name,'') AS student_name, d.ip, d.created_at
FROM material_download_logs d
JOIN materials m ON m.id = d.material_id
LEFT JOIN guardians g ON g.id = d.guardian_id
LEFT JOIN students s ON s.id = d.student_id
WHERE 1 = 1`
	args := make([]any, 0, 2)
	if materialID != "" {
		query += ` AND d.material_id = ?`
		args = append(args, materialID)
	}
	query += ` ORDER BY d.created_at DESC LIMIT ?`
	args = append(args, limit)

	var rows []struct {
		ID            string
		MaterialID    string
		MaterialName  string
		FileID        string
		GuardianID    string
		GuardianName  string
		GuardianPhone string
		StudentName   string
		IP            string
		CreatedAt     time.Time
	}
	if err := r.db.WithContext(ctx).Raw(query, args...).Scan(&rows).Error; err != nil {
		return nil, err
	}
	logs := make([]biz.MaterialDownloadLog, 0, len(rows))
	for _, row := range rows {
		name := row.GuardianName
		if name == "" {
			name = row.GuardianPhone
		}
		logs = append(logs, biz.MaterialDownloadLog{
			ID:           row.ID,
			MaterialID:   row.MaterialID,
			MaterialName: row.MaterialName,
			FileID:       row.FileID,
			GuardianID:   row.GuardianID,
			GuardianName: name,
			StudentName:  row.StudentName,
			IP:           row.IP,
			CreatedAt:    row.CreatedAt,
		})
	}
	return logs, nil
}
