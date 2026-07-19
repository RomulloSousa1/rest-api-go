package postgres

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/RomulloSousa1/rest-api-go/internal/domain/entity"
	"github.com/RomulloSousa1/rest-api-go/internal/domain/repository"

	"github.com/google/uuid"
)

type userRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) repository.UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) Save(user *entity.User) error {
	query := `
	INSERT INTO users (id, name, email, password) 
	VALUES ($1, $2, $3, $4)
	RETURNING created_at
	`
	return r.db.QueryRow(query, user.ID, user.Name, user.Email, user.Password).Scan(&user.CreatedAt)
}

func (r *userRepository) FindByID(id uuid.UUID) (*entity.User, error) {
	fmt.Println(id)

	query := `
	SELECT id, name, email, password, created_at 
	FROM users
	WHERE id = $1
	`
	user := &entity.User{}
	err := r.db.QueryRow(query, id).Scan(&user.ID, &user.Name, &user.Email, &user.Password, &user.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, errors.New("Usuário não encontrado")
	}

	if err != nil {
		return nil, err
	}

	return user, nil
}

func (r *userRepository) FindByEmail(email string) (*entity.User, error) {
	query := `
	SELECT id, name, email, password, created_at 
	FROM users
	WHERE email = $1
	`

	user := &entity.User{}
	err := r.db.QueryRow(query, email).Scan(&user.ID, &user.Name, &user.Email, &user.Password, &user.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, errors.New("Usuário não encontrado")
	}

	if err != nil {
		return nil, err
	}

	return user, nil
}

func (r *userRepository) FindAll() ([]*entity.User, error) {
	query := `
	SELECT id, name, email, password, created_at 
	FROM users
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var users []*entity.User

	for rows.Next() {
		user := &entity.User{}

		err := rows.Scan(&user.ID, &user.Name, &user.Email, &user.Password, &user.CreatedAt)

		if err != nil {
			return nil, err
		}

		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	if users == nil {
		users = []*entity.User{}
	}

	return users, nil
}

func (r *userRepository) Update(user *entity.User) error {
	query := `
	UPDATE users 
	SET name = $1, email = $2
	WHERE id = $3
	RETURNING created_at
	`

	err := r.db.QueryRow(query, user.Name, user.Email, user.ID).Scan(&user.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return errors.New("Usuário não encontrado")
	}

	return err
}

func (r *userRepository) Delete(id uuid.UUID) error {
	query := `
	DELETE FROM users
	WHERE id = $1
	`

	result, err := r.db.Exec(query, id)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return errors.New("Usuário não encontrado")
	}

	return nil
}
