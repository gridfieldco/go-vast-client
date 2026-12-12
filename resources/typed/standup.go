package typed

// Hand-written typed methods for two cluster stand-up calls that VAST's published OpenAPI schema
// does not describe, so the code generator does not emit them: the install_schema singleton under
// the VMS resource, and run_pre_install_validations under the clusters resource. They follow the
// same shape as the generated extra methods in this package (a WithContext variant and a wrapper
// that supplies the resource's stored context), and live in their own file so a regeneration of the
// *_autogen.go files leaves them in place. Gridfield's fork carries them because the driver's
// cluster stand-up needs them; see the driver's Cluster.StandUp.

import (
	"context"
	"net/http"

	"github.com/vast-data/go-vast-client/core"
)

// InstallSchema_Body is the body of the install_schema POST and PATCH: the management inner VIP the
// cluster serves VMS on, and the HTTPS port VMS listens on. VMS reports the port it listens on and
// refuses any other, so the caller sends the port it already reached VMS on.
type InstallSchema_Body struct {
	MgmtInnerVip string `json:"mgmt_inner_vip,omitempty" yaml:"mgmt_inner_vip,omitempty" required:"true" doc:"The cluster's management inner VIP"`
	SslPort      int    `json:"ssl_port,omitempty" yaml:"ssl_port,omitempty" required:"true" doc:"The HTTPS port VMS listens on"`
}

// VmsInstallSchemaWithContext_GET reads the install schema singleton.
//
// method: GET
// url: /vms/install_schema/
func (r *Vms) VmsInstallSchemaWithContext_GET(ctx context.Context) (core.Record, error) {
	return core.Request[core.Record](ctx, r.Untyped.GetResourceMap()[r.GetResourceType()], http.MethodGet, "/vms/install_schema/", nil, nil)
}

// VmsInstallSchema_GET reads the install schema singleton with the resource's stored context.
func (r *Vms) VmsInstallSchema_GET() (core.Record, error) {
	return r.VmsInstallSchemaWithContext_GET(r.Untyped.GetCtx())
}

// VmsInstallSchemaWithContext_POST starts the install schema.
//
// method: POST
// url: /vms/install_schema/
func (r *Vms) VmsInstallSchemaWithContext_POST(ctx context.Context, body *InstallSchema_Body) (core.Record, error) {
	reqBody, err := core.NewParamsFromStruct(body)
	if err != nil {
		return nil, err
	}
	return core.Request[core.Record](ctx, r.Untyped.GetResourceMap()[r.GetResourceType()], http.MethodPost, "/vms/install_schema/", nil, reqBody)
}

// VmsInstallSchema_POST starts the install schema with the resource's stored context.
func (r *Vms) VmsInstallSchema_POST(body *InstallSchema_Body) (core.Record, error) {
	return r.VmsInstallSchemaWithContext_POST(r.Untyped.GetCtx(), body)
}

// VmsInstallSchemaWithContext_PATCH applies the install schema, which VMS answers once it is
// clustered.
//
// method: PATCH
// url: /vms/install_schema/
func (r *Vms) VmsInstallSchemaWithContext_PATCH(ctx context.Context, body *InstallSchema_Body) (core.Record, error) {
	reqBody, err := core.NewParamsFromStruct(body)
	if err != nil {
		return nil, err
	}
	return core.Request[core.Record](ctx, r.Untyped.GetResourceMap()[r.GetResourceType()], http.MethodPatch, "/vms/install_schema/", nil, reqBody)
}

// VmsInstallSchema_PATCH applies the install schema with the resource's stored context.
func (r *Vms) VmsInstallSchema_PATCH(body *InstallSchema_Body) (core.Record, error) {
	return r.VmsInstallSchemaWithContext_PATCH(r.Untyped.GetCtx(), body)
}

// RunPreInstallValidations_Body is the body of run_pre_install_validations: the cluster name.
type RunPreInstallValidations_Body struct {
	Name string `json:"name,omitempty" yaml:"name,omitempty" required:"true" doc:"The cluster name"`
}

// ClusterRunPreInstallValidationsWithContext_POST runs the cluster's pre-install validations, whose
// issues the caller then reads from /issues/pre_install_validations/.
//
// method: POST
// url: /clusters/run_pre_install_validations/
func (r *Cluster) ClusterRunPreInstallValidationsWithContext_POST(ctx context.Context, body *RunPreInstallValidations_Body) (core.Record, error) {
	reqBody, err := core.NewParamsFromStruct(body)
	if err != nil {
		return nil, err
	}
	return core.Request[core.Record](ctx, r.Untyped.GetResourceMap()[r.GetResourceType()], http.MethodPost, "/clusters/run_pre_install_validations/", nil, reqBody)
}

// ClusterRunPreInstallValidations_POST runs the cluster's pre-install validations with the
// resource's stored context.
func (r *Cluster) ClusterRunPreInstallValidations_POST(body *RunPreInstallValidations_Body) (core.Record, error) {
	return r.ClusterRunPreInstallValidationsWithContext_POST(r.Untyped.GetCtx(), body)
}
