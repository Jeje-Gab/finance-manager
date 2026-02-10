package repository

import (
	"context"
	"database/sql"
	"fmt"

	"finance-manager/internal/entity"
)

// TagRepository interface define operações para tags
type TagRepository interface {
	Create(ctx context.Context, tag *entity.Tag) error
	FindByID(ctx context.Context, id int64) (*entity.Tag, error)
	FindAll(ctx context.Context) ([]*entity.Tag, error)
	FindByType(ctx context.Context, tagType entity.TagType) ([]*entity.Tag, error)
	Update(ctx context.Context, tag *entity.Tag) error
	Delete(ctx context.Context, id int64) error
}

// tagRepository implementação concreta
type tagRepository struct {
	db *sql.DB
}

// NewTagRepository cria uma nova instância do repositório
func NewTagRepository(db *sql.DB) TagRepository {
	return &tagRepository{db: db}
}

// Create cria uma nova tag
func (r *tagRepository) Create(ctx context.Context, tag *entity.Tag) error {
	query := `
		INSERT INTO tags (name, type, color)
		VALUES ($1, $2, $3)
		RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRowContext(
		ctx,
		query,
		tag.Name,
		tag.Type,
		tag.Color,
	).Scan(&tag.ID, &tag.CreatedAt, &tag.UpdatedAt)

	if err != nil {
		return fmt.Errorf("erro ao criar tag: %w", err)
	}

	return nil
}

// FindByID busca uma tag por ID
func (r *tagRepository) FindByID(ctx context.Context, id int64) (*entity.Tag, error) {
	query := `
		SELECT id, name, type, color, created_at, updated_at
		FROM tags
		WHERE id = $1
	`

	tag := &entity.Tag{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&tag.ID,
		&tag.Name,
		&tag.Type,
		&tag.Color,
		&tag.CreatedAt,
		&tag.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, entity.ErrTagNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("erro ao buscar tag: %w", err)
	}

	return tag, nil
}

// FindAll retorna todas as tags
func (r *tagRepository) FindAll(ctx context.Context) ([]*entity.Tag, error) {
	query := `
		SELECT id, name, type, color, created_at, updated_at
		FROM tags
		ORDER BY type, name
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar tags: %w", err)
	}
	defer rows.Close()

	var tags []*entity.Tag
	for rows.Next() {
		tag := &entity.Tag{}
		err := rows.Scan(
			&tag.ID,
			&tag.Name,
			&tag.Type,
			&tag.Color,
			&tag.CreatedAt,
			&tag.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("erro ao escanear tag: %w", err)
		}
		tags = append(tags, tag)
	}

	return tags, nil
}

// FindByType retorna tags de um tipo específico
func (r *tagRepository) FindByType(ctx context.Context, tagType entity.TagType) ([]*entity.Tag, error) {
	query := `
		SELECT id, name, type, color, created_at, updated_at
		FROM tags
		WHERE type = $1
		ORDER BY name
	`

	rows, err := r.db.QueryContext(ctx, query, tagType)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar tags por tipo: %w", err)
	}
	defer rows.Close()

	var tags []*entity.Tag
	for rows.Next() {
		tag := &entity.Tag{}
		err := rows.Scan(
			&tag.ID,
			&tag.Name,
			&tag.Type,
			&tag.Color,
			&tag.CreatedAt,
			&tag.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("erro ao escanear tag: %w", err)
		}
		tags = append(tags, tag)
	}

	return tags, nil
}

// Update atualiza uma tag
func (r *tagRepository) Update(ctx context.Context, tag *entity.Tag) error {
	query := `
		UPDATE tags
		SET name = $1, type = $2, color = $3, updated_at = CURRENT_TIMESTAMP
		WHERE id = $4
	`

	result, err := r.db.ExecContext(
		ctx,
		query,
		tag.Name,
		tag.Type,
		tag.Color,
		tag.ID,
	)

	if err != nil {
		return fmt.Errorf("erro ao atualizar tag: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("erro ao verificar linhas afetadas: %w", err)
	}

	if rowsAffected == 0 {
		return entity.ErrTagNotFound
	}

	return nil
}

// Delete remove uma tag
func (r *tagRepository) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM tags WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("erro ao deletar tag: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("erro ao verificar linhas afetadas: %w", err)
	}

	if rowsAffected == 0 {
		return entity.ErrTagNotFound
	}

	return nil
}
