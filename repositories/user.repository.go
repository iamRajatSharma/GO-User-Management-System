package repositories

import (
	"context"
	"fmt"

	"github.com/iamrajatsharma/user-crud-app/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	DB *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) *UserRepository {
	return &UserRepository{
		DB: db,
	}
}

func (userRepository *UserRepository) GetAllUsers() ([]models.GetUser, error) {

	query := `SELECT id, name, email, created_at, updated_at from users order by id desc`

	rows, err := userRepository.DB.Query(context.Background(), query)
	if err != nil {
		return nil, fmt.Errorf("Failed to fetch users : %w", err)
	}

	defer rows.Close()

	var users []models.GetUser
	for rows.Next() {
		var user models.GetUser
		err := rows.Scan(&user.Id, &user.Name, &user.Email, &user.CreatedAt, &user.UpdatedAt)

		if err != nil {
			return nil, fmt.Errorf("failed to scan user: %w", err)
		}

		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating users %w", err)
	}
	return users, nil
}

func (userRepository *UserRepository) GetUserById(id string) (models.GetUser, error) {

	var user models.GetUser

	query := `SELECT id, name, email, created_at, updated_at from users where id=$1`
	err := userRepository.DB.QueryRow(context.Background(), query, id).Scan(&user.Id, &user.Name, &user.Email, &user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		return models.GetUser{}, fmt.Errorf("Failed to fetch %w", err)
	}

	return user, nil
}

func (userRepository *UserRepository) UpdateUser(input models.UpdateUser, id string) (models.GetUser, error) {
	query := `UPDATE users set name=$1, email=$2, password=$3 where id=$4 returning id, name, email, created_at, updated_at`

	var user models.GetUser
	err := userRepository.DB.QueryRow(context.Background(), query, input.Name, input.Email, input.Password, id).Scan(&user.Id, &user.Name, &user.Email, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return models.GetUser{}, fmt.Errorf("Failed to fetch %w", err)
	}

	return user, nil
}

func (userRepository *UserRepository) DeleteUser(id string) (string, error) {
	query := `DELETE FROM users where id=$1`

	result, err := userRepository.DB.Exec(context.Background(), query, id)
	if err != nil {
		return "", err
	}

	if result.RowsAffected() == 0 {
		return "Nothing update in DB", nil
	}

	return "User Deleted successfully", nil

}

func (userRepository *UserRepository) AddUser(input models.UpdateUser) (models.GetUser, error) {
	var user models.GetUser
	query := `insert into users(name, email, password) values($1, $2, $3) returning id, name, email, created_at, updated_at`

	err := userRepository.DB.QueryRow(context.Background(), query, input.Name, input.Email, input.Password).Scan(&user.Id, &user.Name, &user.Email, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return models.GetUser{}, err
	}

	return user, nil
}
