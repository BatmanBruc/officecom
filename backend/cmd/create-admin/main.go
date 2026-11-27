package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net/mail"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"officecom/backend/internal/config"
	"officecom/backend/internal/database"
	"officecom/backend/internal/domain"
	"officecom/backend/internal/logging"
	"officecom/backend/internal/repository"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "create-admin:", err)
		os.Exit(1)
	}
}

func run() error {
	var (
		email      string
		password   string
		lastName   string
		firstName  string
		middleName string
		phone      string
		force      bool
	)
	flag.StringVar(&email, "email", "", "email администратора (или ADMIN_EMAIL)")
	flag.StringVar(&password, "password", "", "пароль администратора (или ADMIN_PASSWORD)")
	flag.StringVar(&lastName, "last-name", "", "фамилия (или ADMIN_LAST_NAME)")
	flag.StringVar(&firstName, "first-name", "", "имя (или ADMIN_FIRST_NAME)")
	flag.StringVar(&middleName, "middle-name", "", "отчество (или ADMIN_MIDDLE_NAME)")
	flag.StringVar(&phone, "phone", "", "телефон администратора (или ADMIN_PHONE)")
	flag.BoolVar(&force, "force", false, "создать администратора, даже если администраторы уже есть")
	flag.Parse()

	if email == "" {
		email = os.Getenv("ADMIN_EMAIL")
	}
	if password == "" {
		password = os.Getenv("ADMIN_PASSWORD")
	}
	if lastName == "" {
		lastName = os.Getenv("ADMIN_LAST_NAME")
	}
	if firstName == "" {
		firstName = os.Getenv("ADMIN_FIRST_NAME")
	}
	if middleName == "" {
		middleName = os.Getenv("ADMIN_MIDDLE_NAME")
	}
	if phone == "" {
		phone = os.Getenv("ADMIN_PHONE")
	}

	email = strings.ToLower(strings.TrimSpace(email))
	password = strings.TrimSpace(password)
	lastName = strings.TrimSpace(lastName)
	firstName = strings.TrimSpace(firstName)
	middleName = strings.TrimSpace(middleName)
	phone = strings.TrimSpace(phone)

	if email == "" {
		return errors.New("укажите -email или ADMIN_EMAIL")
	}
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email {
		return errors.New("некорректный email")
	}
	if len(password) < 8 {
		return errors.New("пароль должен быть не короче 8 символов")
	}
	if len(password) > 72 {
		return errors.New("пароль должен быть не длиннее 72 символов")
	}
	if lastName == "" || firstName == "" {
		return errors.New("укажите фамилию и имя: -last-name и -first-name")
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	log := logging.New(cfg)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := database.Open(ctx, cfg, log)
	if err != nil {
		return err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	defer sqlDB.Close()

	if err := database.Migrate(ctx, db); err != nil {
		return err
	}

	repos := repository.New(db)

	var adminCount int64
	if err := db.WithContext(ctx).
		Model(&domain.User{}).
		Where("role = ?", domain.RoleAdmin).
		Count(&adminCount).Error; err != nil {
		return fmt.Errorf("count admins: %w", err)
	}
	if adminCount > 0 && !force {
		return fmt.Errorf(
			"администратор уже существует (найдено: %d); используйте -force для создания ещё одного",
			adminCount,
		)
	}

	if _, err := repos.Users.FindByEmail(ctx, email); err == nil {
		return fmt.Errorf("пользователь с email %s уже существует", email)
	} else if !errors.Is(err, repository.ErrNotFound) {
		return fmt.Errorf("check email: %w", err)
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	admin := &domain.User{
		ID:           uuid.New(),
		Role:         domain.RoleAdmin,
		LastName:     lastName,
		FirstName:    firstName,
		MiddleName:   middleName,
		Email:        email,
		Phone:        phone,
		PasswordHash: string(passwordHash),
		IsActive:     true,
	}
	if err := repos.Users.Create(ctx, admin); err != nil {
		return fmt.Errorf("create admin: %w", err)
	}

	fmt.Printf("admin created: id=%s email=%s\n", admin.ID, admin.Email)
	return nil
}
