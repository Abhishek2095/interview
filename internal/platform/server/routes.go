package server

import (
	"net/http"

	"gorm.io/gorm"

	"github.com/Abhishek2095/interview/internal/app"
	"github.com/Abhishek2095/interview/internal/authz"
	"github.com/Abhishek2095/interview/internal/permission"
	"github.com/Abhishek2095/interview/internal/platform/middleware"
	"github.com/Abhishek2095/interview/internal/resource"
	"github.com/Abhishek2095/interview/internal/role"
	"github.com/Abhishek2095/interview/internal/rolemap"
	"github.com/Abhishek2095/interview/internal/tenant"
	"github.com/Abhishek2095/interview/internal/user"
	"github.com/Abhishek2095/interview/pkg/cache"
	"github.com/Abhishek2095/interview/pkg/logger"
)

func NewRouter(log logger.Logger, db *gorm.DB, c cache.Cache) http.Handler {
	mux := http.NewServeMux()

	// Health
	health := &HealthHandler{DB: db, Cache: c, Log: log}
	mux.HandleFunc("GET /live", health.Live)
	mux.HandleFunc("GET /ready", health.Ready)

	// Tenant
	tenantH := tenant.NewHandler(tenant.NewTenantService(tenant.NewTenantRepository(db), log), log)
	mux.HandleFunc("POST /tenants", tenantH.Create)
	mux.HandleFunc("GET /tenants/{id}", tenantH.Get)
	mux.HandleFunc("PUT /tenants/{id}", tenantH.Update)
	mux.HandleFunc("DELETE /tenants/{id}", tenantH.Delete)
	mux.HandleFunc("GET /tenants", tenantH.List)

	// User
	userH := user.NewHandler(user.NewUserService(user.NewUserRepository(db), log), log)
	mux.HandleFunc("POST /users", userH.Create)
	mux.HandleFunc("GET /users/{id}", userH.Get)
	mux.HandleFunc("PUT /users/{id}", userH.Update)
	mux.HandleFunc("DELETE /users/{id}", userH.Delete)
	mux.HandleFunc("GET /users", userH.List)

	// Resource
	resourceH := resource.NewHandler(resource.NewResourceService(resource.NewResourceRepository(db), log), log)
	mux.HandleFunc("POST /resources", resourceH.Create)
	mux.HandleFunc("GET /resources/{id}", resourceH.Get)
	mux.HandleFunc("PUT /resources/{id}", resourceH.Update)
	mux.HandleFunc("DELETE /resources/{id}", resourceH.Delete)
	mux.HandleFunc("GET /resources", resourceH.List)

	// Permission
	permRepo := permission.NewPermissionRepository(db)
	permH := permission.NewHandler(permission.NewPermissionService(permRepo, log), log)
	mux.HandleFunc("POST /permissions", permH.Create)
	mux.HandleFunc("GET /permissions/{id}", permH.Get)
	mux.HandleFunc("PUT /permissions/{id}", permH.Update)
	mux.HandleFunc("DELETE /permissions/{id}", permH.Delete)
	mux.HandleFunc("GET /permissions", permH.List)

	// Role
	roleRepo := role.NewRoleRepository(db)
	roleH := role.NewHandler(role.NewRoleService(roleRepo, log), log)
	mux.HandleFunc("POST /roles", roleH.Create)
	mux.HandleFunc("GET /roles/{id}", roleH.Get)
	mux.HandleFunc("PUT /roles/{id}", roleH.Update)
	mux.HandleFunc("DELETE /roles/{id}", roleH.Delete)
	mux.HandleFunc("GET /roles", roleH.List)
	mux.HandleFunc("POST /roles/{id}/access", roleH.AddAccess)
	mux.HandleFunc("DELETE /roles/{id}/access", roleH.RemoveAccess)
	mux.HandleFunc("GET /roles/{id}/access", roleH.GetAccess)

	// RoleMap (role assignments)
	rolemapRepo := rolemap.NewRoleMapRepository(db)
	rolemapH := rolemap.NewHandler(rolemap.NewRoleMapService(rolemapRepo, log), log)
	mux.HandleFunc("POST /role-assignments", rolemapH.Assign)
	mux.HandleFunc("DELETE /role-assignments", rolemapH.Revoke)
	mux.HandleFunc("GET /users/{user_id}/role-assignments", rolemapH.GetByUser)
	mux.HandleFunc("GET /roles/{role_id}/role-assignments", rolemapH.GetByRole)

	// Authz check — wires all authz dependencies into CanAccessService
	userRepo := user.NewUserRepository(db)
	canAccessSvc := app.NewCanAccessService(
		userRepo,
		rolemapRepo,
		roleRepo,
		permRepo,
		c,
		log,
	)
	authzH := authz.NewHandler(authz.NewChecker(canAccessSvc), log)
	mux.HandleFunc("POST /authz/check", authzH.Check)

	return middleware.Chain(mux,
		middleware.Recovery(log),
		middleware.RequestLogger(log),
	)
}
