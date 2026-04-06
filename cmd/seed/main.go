package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"autolink/internal/infrastructure/config"
	"autolink/internal/infrastructure/database"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	db, err := database.NewPostgresPool(cfg.DBURL)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer db.Close()

	ctx := context.Background()

	// ── 1. Create tenant ─────────────────────────────────────────────────────
	tenantID := uuid.New()
	_, err = db.Exec(ctx, `
		INSERT INTO tenants (id, name, slug, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, TRUE, $4, $4)
		ON CONFLICT (slug) DO NOTHING`,
		tenantID, "Autolink HQ", "autolink", time.Now(),
	)
	if err != nil {
		log.Fatalf("failed to create tenant: %v", err)
	}

	// Fetch actual tenant ID in case it already existed
	err = db.QueryRow(ctx, `SELECT id FROM tenants WHERE slug = 'autolink'`).Scan(&tenantID)
	if err != nil {
		log.Fatalf("failed to fetch tenant: %v", err)
	}
	fmt.Printf("✔ Tenant ID : %s\n", tenantID)

	// ── 2. Create roles ───────────────────────────────────────────────────────
	adminRoleID := uuid.New()
	memberRoleID := uuid.New()

	for _, role := range []struct {
		id   uuid.UUID
		name string
		desc string
	}{
		{adminRoleID, "admin", "Full access"},
		{memberRoleID, "member", "Default member"},
	} {
		_, err = db.Exec(ctx, `
			INSERT INTO roles (id, tenant_id, name, description, created_at)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (tenant_id, name) DO NOTHING`,
			role.id, tenantID, role.name, role.desc, time.Now(),
		)
		if err != nil {
			log.Fatalf("failed to create role %s: %v", role.name, err)
		}
	}

	// Fetch actual role IDs in case they already existed
	err = db.QueryRow(ctx, `SELECT id FROM roles WHERE tenant_id=$1 AND name='admin'`, tenantID).Scan(&adminRoleID)
	if err != nil {
		log.Fatalf("failed to fetch admin role: %v", err)
	}
	fmt.Printf("✔ Admin Role ID  : %s\n", adminRoleID)
	fmt.Printf("✔ Member Role ID : %s\n", memberRoleID)

	// ── 3. Create admin user ──────────────────────────────────────────────────
	adminEmail := "admin@autolink.dev"
	adminPassword := "Admin@1234"

	hash, err := bcrypt.GenerateFromPassword([]byte(adminPassword), bcrypt.DefaultCost)
	if err != nil {
		log.Fatalf("failed to hash password: %v", err)
	}

	adminUserID := uuid.New()
	_, err = db.Exec(ctx, `
		INSERT INTO users (id, email, password_hash, first_name, last_name, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, 'Admin', 'User', TRUE, $4, $4)
		ON CONFLICT (email) DO NOTHING`,
		adminUserID, adminEmail, string(hash), time.Now(),
	)
	if err != nil {
		log.Fatalf("failed to create admin user: %v", err)
	}

	// Fetch actual user ID in case already existed
	err = db.QueryRow(ctx, `SELECT id FROM users WHERE email=$1`, adminEmail).Scan(&adminUserID)
	if err != nil {
		log.Fatalf("failed to fetch admin user: %v", err)
	}
	fmt.Printf("✔ Admin User ID  : %s\n", adminUserID)

	// ── 4. Assign admin user to tenant with admin role ────────────────────────
	_, err = db.Exec(ctx, `
		INSERT INTO user_tenants (id, user_id, tenant_id, role_id, joined_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (user_id, tenant_id) DO NOTHING`,
		uuid.New(), adminUserID, tenantID, adminRoleID, time.Now(),
	)
	if err != nil {
		log.Fatalf("failed to assign admin to tenant: %v", err)
	}

	fmt.Println("\n✅ Seed complete!")
	fmt.Println("──────────────────────────────────────")
	fmt.Printf("  Tenant ID  : %s\n", tenantID)
	fmt.Printf("  Email      : %s\n", adminEmail)
	fmt.Printf("  Password   : %s\n", adminPassword)
	fmt.Println("──────────────────────────────────────")
	fmt.Println("Login with:")
	fmt.Printf(`  curl -X POST http://localhost:8080/auth/login \` + "\n")
	fmt.Printf(`    -H "Content-Type: application/json" \` + "\n")
	fmt.Printf(`    -d '{"email":"%s","password":"%s","tenant_id":"%s"}'`+"\n", adminEmail, adminPassword, tenantID)
}
