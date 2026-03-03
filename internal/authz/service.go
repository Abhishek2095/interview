package authz

import (
	"context"

	"github.com/Abhishek2095/interview/internal/app"
	"github.com/Abhishek2095/interview/internal/permission"
)

type CheckRequest struct {
	TenantID     uint   `json:"tenant_id"     validate:"required"`
	UserID       uint   `json:"user_id"       validate:"required"`
	ResourceType string `json:"resource_type" validate:"required"`
	ResourceID   string `json:"resource_id"   validate:"required"`
	AccessLevel  string `json:"access_level"  validate:"required,oneof=admin write read"`
}

type CheckResponse struct {
	Allowed bool `json:"allowed"`
}

type Checker interface {
	Check(ctx context.Context, req *CheckRequest) (*CheckResponse, error)
}

type checker struct {
	svc *app.CanAccessService
}

func NewChecker(svc *app.CanAccessService) Checker {
	return &checker{svc: svc}
}

func (c *checker) Check(ctx context.Context, req *CheckRequest) (*CheckResponse, error) {
	resp, err := c.svc.CanAccess(ctx, &app.CanAccessRequest{
		TenantID:     req.TenantID,
		UserID:       req.UserID,
		ResourceType: req.ResourceType,
		ResourceID:   req.ResourceID,
		AccessLevel:  permission.AccessLevel(req.AccessLevel),
	})
	if err != nil {
		return nil, err
	}
	return &CheckResponse{Allowed: resp.Allowed}, nil
}
