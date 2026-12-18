// Package docs memasang dokumentasi OpenAPI (Huma) di /api/docs.
//
// ponytail: spec ditulis manual sebagai tabel, handler Gin tidak disentuh.
// Kalau route berubah, tabel ini harus ikut diubah. Upgrade: pindahkan handler
// ke huma.Register supaya spec turun dari tipe input/output.
package docs

import (
	"reflect"
	"regexp"
	"slices"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humagin"
	"github.com/gin-gonic/gin"
	"latih.in-be/internal/model"
)

// Envelope mencerminkan helper.Response (utils/helper/statusHandler.go).
type Envelope[T any] struct {
	Code    int    `json:"code" example:"200"`
	Status  string `json:"status" example:"success"`
	Message string `json:"message"`
	Data    T      `json:"data,omitempty"`
	Token   string `json:"token,omitempty" doc:"Access token, hanya pada login"`
}

// List mencerminkan gin.H{"data": ..., "total": ...} pada endpoint daftar.
type List[T any] struct {
	Data  []T `json:"data"`
	Total int `json:"total"`
}

type ErrorBody struct {
	Code    int    `json:"code" example:"400"`
	Status  string `json:"status" example:"error"`
	Message string `json:"message"`
}

type fileForm struct {
	File string `json:"file" format:"binary"`
}

func ok[T any]() any  { return Envelope[T]{} }
func lst[T any]() any { return Envelope[List[T]]{} }
func arr[T any]() any { return Envelope[[]T]{} }

func param(in, name, typ, desc string, req bool) *huma.Param {
	return &huma.Param{Name: name, In: in, Required: req, Description: desc, Schema: &huma.Schema{Type: typ}}
}

func qi(name string, req bool) *huma.Param { return param("query", name, "integer", "", req) }
func qs(name string, req bool) *huma.Param { return param("query", name, "string", "", req) }
func pid() *huma.Param                     { return param("path", "id", "integer", "", true) }

var page = []*huma.Param{
	param("query", "limit", "integer", "Default 20", false),
	param("query", "offset", "integer", "Default 0", false),
}

var (
	adminLecturer = []model.Role{model.RoleAdmin, model.RoleLecturer}
	adminOnly     = []model.Role{model.RoleAdmin}
	adminSuper    = []model.Role{model.RoleAdmin, model.RoleSuperAdmin}
)

type ep struct {
	method, path, tag, summary string
	roles                      []model.Role // kosong = semua user login
	public                     bool
	params                     []*huma.Param
	json, form                 any // body application/json atau multipart/form-data
	res                        any // Envelope[...] untuk 200
	desc                       string
}

func p(ps ...*huma.Param) []*huma.Param        { return ps }
func withPage(ps ...*huma.Param) []*huma.Param { return append(ps, page...) }

var endpoints = slices.Concat(userDocs, examDocs, subjectDocs, questionDocs, examSessionDocs, userAnswerDocs, xlsPathDocs)

var nonAlnum = regexp.MustCompile(`[^a-z0-9]+`)

func opID(method, path string) string {
	return strings.ToLower(method) + "-" + strings.Trim(nonAlnum.ReplaceAllString(strings.ToLower(path), "-"), "-")
}

// Mount memasang /docs, /openapi.json, /openapi.yaml di grup g (mis. /api).
func Mount(r *gin.Engine, g *gin.RouterGroup) {
	cfg := huma.DefaultConfig("Bank Soal API", "1.0.0")
	cfg.Info.Description = "API latih.in. Semua endpoint selain login dan `GET /user/id` butuh header `Authorization: Bearer <token>`. super_admin selalu lolos pembatasan role."
	cfg.Servers = []*huma.Server{{URL: "/api"}}
	cfg.Components.SecuritySchemes = map[string]*huma.SecurityScheme{
		"bearer": {Type: "http", Scheme: "bearer", BearerFormat: "JWT"},
	}
	api := humagin.NewWithGroup(r, g, cfg)

	oapi := api.OpenAPI()
	reg := oapi.Components.Schemas
	schema := func(v any) *huma.Schema { return huma.SchemaFromType(reg, reflect.TypeOf(v)) }
	jsonRes := func(desc string, v any) *huma.Response {
		return &huma.Response{Description: desc, Content: map[string]*huma.MediaType{"application/json": {Schema: schema(v)}}}
	}

	for _, e := range endpoints {
		op := &huma.Operation{
			OperationID: opID(e.method, e.path),
			Method:      e.method,
			Path:        e.path,
			Tags:        []string{e.tag},
			Summary:     e.summary,
			Description: e.desc,
			Parameters:  e.params,
			Responses:   map[string]*huma.Response{"400": jsonRes("Request tidak valid", ErrorBody{})},
		}
		if e.res != nil {
			op.Responses["200"] = jsonRes("OK", e.res)
		} else {
			op.Responses["200"] = &huma.Response{Description: "OK"}
		}
		if e.json != nil {
			op.RequestBody = &huma.RequestBody{Required: true, Content: map[string]*huma.MediaType{"application/json": {Schema: schema(e.json)}}}
		}
		if e.form != nil {
			op.RequestBody = &huma.RequestBody{Required: true, Content: map[string]*huma.MediaType{"multipart/form-data": {Schema: schema(e.form)}}}
		}
		if !e.public {
			op.Security = []map[string][]string{{"bearer": {}}}
			op.Responses["401"] = jsonRes("Token tidak ada atau tidak valid", ErrorBody{})
		}
		if len(e.roles) > 0 {
			names := make([]string, len(e.roles))
			for i, r := range e.roles {
				names[i] = string(r)
			}
			op.Description = strings.TrimSpace(op.Description + "\n\nRole: " + strings.Join(names, ", ") + " (dan super_admin).")
			op.Responses["403"] = jsonRes("Role tidak diizinkan", ErrorBody{})
		}
		oapi.AddOperation(op)
	}
}
