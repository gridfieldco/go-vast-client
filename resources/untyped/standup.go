package untyped

import (
	"context"
	"net/http"

	"github.com/vast-data/go-vast-client/core"
)

// Hand-written untyped methods for two cluster stand-up calls that VAST's published OpenAPI schema
// does not describe, so the code generator does not emit them: install_schema under the VMS
// resource, and run_pre_install_validations under the clusters resource. They follow the shape of
// the generated extra methods in this package, a WithContext variant and a wrapper that supplies the
// resource's stored context, and live in their own file so a regeneration of the *_autogen.go files
// leaves them in place. Gridfield's fork carries them because the driver's cluster stand-up needs
// them; see the driver's Cluster.StandUp.

// VmsInstallSchemaWithContext_POST posts the install schema, whose body carries the management inner
// VIP the cluster serves VMS on and the HTTPS port VMS listens on.
//
// method: POST
// url: /vms/install_schema/
func (v *Vms) VmsInstallSchemaWithContext_POST(ctx context.Context, body core.Params) (core.Record, error) {
	result, err := core.Request[core.Record](ctx, v, http.MethodPost, "vms/install_schema/", nil, body)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// VmsInstallSchema_POST posts the install schema with the resource's stored context.
func (v *Vms) VmsInstallSchema_POST(body core.Params) (core.Record, error) {
	return v.VmsInstallSchemaWithContext_POST(v.Rest.GetCtx(), body)
}

// ClusterRunPreInstallValidationsWithContext_POST runs the cluster's pre-install validations, whose
// issues the caller then reads from the issues resource at /issues/pre_install_validations/.
//
// method: POST
// url: /clusters/run_pre_install_validations/
func (c *Cluster) ClusterRunPreInstallValidationsWithContext_POST(ctx context.Context, body core.Params) (core.Record, error) {
	result, err := core.Request[core.Record](ctx, c, http.MethodPost, "clusters/run_pre_install_validations/", nil, body)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ClusterRunPreInstallValidations_POST runs the cluster's pre-install validations with the
// resource's stored context.
func (c *Cluster) ClusterRunPreInstallValidations_POST(body core.Params) (core.Record, error) {
	return c.ClusterRunPreInstallValidationsWithContext_POST(c.Rest.GetCtx(), body)
}

// ClusterPreInstallValidationIssuesWithContext_GET reads the issues the cluster's last pre-install
// validation found, which the caller runs with ClusterRunPreInstallValidations_POST; that call's
// answer carries the issues no more than the published schema does, so the result is read here. The
// path names the issues resource rather than the clusters resource, and this method is on Cluster
// because it belongs to the same stand-up capability as the run above, which saves wiring a resource
// of its own for one read.
//
// method: GET
// url: /issues/pre_install_validations/
func (c *Cluster) ClusterPreInstallValidationIssuesWithContext_GET(ctx context.Context) (core.RecordSet, error) {
	result, err := core.Request[core.RecordSet](ctx, c, http.MethodGet, "issues/pre_install_validations/", nil, nil)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ClusterPreInstallValidationIssues_GET reads the pre-install validation issues with the resource's
// stored context.
func (c *Cluster) ClusterPreInstallValidationIssues_GET() (core.RecordSet, error) {
	return c.ClusterPreInstallValidationIssuesWithContext_GET(c.Rest.GetCtx())
}
