package containers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nexora/backend/internal/models"
	"github.com/nexora/backend/internal/modules/notifications"
	"github.com/nexora/backend/internal/runtime"
	"github.com/nexora/backend/internal/util"
	"gorm.io/gorm"
)

type Service struct {
	DB      *gorm.DB
	Runtime runtime.Runtime
	Notify  *notifications.Service
}

func New(db *gorm.DB, rt runtime.Runtime, n *notifications.Service) *Service {
	return &Service{DB: db, Runtime: rt, Notify: n}
}

func (s *Service) getOwned(c *gin.Context, id string) (*models.Container, bool) {
	var cont models.Container
	if err := s.DB.Where("id = ?", id).First(&cont).Error; err != nil {
		util.ErrNotFound(c, "container not found")
		return nil, false
	}
	if cont.UserID != util.CtxUserID(c) && util.CtxRole(c) != "ADMIN" {
		util.ErrForbidden(c, "not your container")
		return nil, false
	}
	return &cont, true
}

func (s *Service) addLog(tx *gorm.DB, containerID, level, msg string) {
	_ = tx.Create(&models.ContainerLog{ID: util.NewID(), ContainerID: containerID, LogLevel: level, Message: msg}).Error
}

// GET /containers/templates
func (s *Service) Templates(c *gin.Context) {
	util.OK(c, http.StatusOK, runtime.Templates())
}

// GET /containers
func (s *Service) List(c *gin.Context) {
	page, limit := util.ParsePage(c)
	var total int64
	_ = s.DB.Model(&models.Container{}).Where("user_id = ?", util.CtxUserID(c)).Count(&total).Error
	var rows []models.Container
	_ = s.DB.Where("user_id = ?", util.CtxUserID(c)).Order("created_at DESC").Offset(util.Offset(page, limit)).Limit(limit).Find(&rows).Error
	util.OKMeta(c, http.StatusOK, rows, util.Page{Page: page, Limit: limit, Total: total})
}

type createReq struct {
	Name        string            `json:"name" binding:"required"`
	Template    string            `json:"template"`
	Image       string            `json:"image"`
	ImageTag    string            `json:"image_tag"`
	CPULimit    float64           `json:"cpu_limit"`
	MemoryLimit int               `json:"memory_limit"`
	Port        string            `json:"port"`
	Env         map[string]string `json:"env"`
}

// POST /containers — deploy
func (s *Service) Create(c *gin.Context) {
	var req createReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.ErrValidation(c, err.Error())
		return
	}
	if req.CPULimit == 0 {
		req.CPULimit = 0.5
	}
	if req.MemoryLimit == 0 {
		req.MemoryLimit = 512
	}
	if req.ImageTag == "" {
		req.ImageTag = "latest"
	}
	// Template fills image defaults
	if req.Template != "" {
		t, ok := runtime.FindTemplate(req.Template)
		if !ok {
			util.ErrValidation(c, "unknown template: "+req.Template)
			return
		}
		if req.Image == "" {
			req.Image = t.Image
			req.ImageTag = t.Tag
		}
		if req.Port == "" {
			req.Port = t.Port
		}
	}
	if req.Image == "" {
		util.ErrValidation(c, "image or template is required")
		return
	}
	spec := runtime.Spec{Name: req.Name, Image: req.Image, Tag: req.ImageTag, CPULimit: req.CPULimit, MemoryLimit: req.MemoryLimit, Port: req.Port, Env: req.Env}
	if err := runtime.ValidateSpec(spec); err != nil {
		util.ErrValidation(c, err.Error())
		return
	}
	// Deployment quota: max 10 active containers per user (MVP)
	var active int64
	_ = s.DB.Model(&models.Container{}).Where("user_id = ? AND status IN ?", util.CtxUserID(c), []string{"Creating", "Deploying", "Running"}).Count(&active).Error
	if active >= 10 {
		util.Err(c, http.StatusTooManyRequests, "quota_exceeded", "container quota exceeded (max 10 active)")
		return
	}
	envJSON, _ := json.Marshal(req.Env)
	cont := &models.Container{
		ID: util.NewID(), UserID: util.CtxUserID(c), Name: req.Name, Image: req.Image, ImageTag: req.ImageTag,
		Status: "Deploying", Runtime: s.Runtime.Name(), CPULimit: req.CPULimit, MemoryLimit: req.MemoryLimit,
		PortMapping: req.Port, EnvVars: string(envJSON),
	}
	if err := s.DB.Create(cont).Error; err != nil {
		util.ErrInternal(c, err.Error())
		return
	}
	runtimeID, err := s.Runtime.Deploy(c.Request.Context(), spec)
	if err != nil {
		_ = s.DB.Model(cont).Updates(map[string]interface{}{"status": "Failed"}).Error
		s.addLog(s.DB, cont.ID, "ERROR", "deploy failed: "+err.Error())
		s.Notify.Create(util.CtxUserID(c), "Container deployment failed", fmt.Sprintf("Container %s failed to deploy: %s", cont.Name, err.Error()), "CONTAINER")
		util.ErrInternal(c, "deploy failed: "+err.Error())
		return
	}
	_ = s.DB.Model(cont).Updates(map[string]interface{}{"status": "Running", "runtime_id": runtimeID}).Error
	s.addLog(s.DB, cont.ID, "INFO", "container deployed via "+s.Runtime.Name()+" runtime, id "+runtimeID)
	s.addLog(s.DB, cont.ID, "INFO", "listening on port "+req.Port)
	s.Notify.Create(util.CtxUserID(c), "Container deployed", fmt.Sprintf("Container %s is now Running.", cont.Name), "CONTAINER")
	// Refresh
	_ = s.DB.Where("id = ?", cont.ID).First(cont).Error
	util.OK(c, http.StatusCreated, cont)
}

func (s *Service) Get(c *gin.Context) {
	cont, ok := s.getOwned(c, c.Param("id"))
	if !ok {
		return
	}
	util.OK(c, http.StatusOK, cont)
}

func (s *Service) lifecycle(c *gin.Context, action string) {
	cont, ok := s.getOwned(c, c.Param("id"))
	if !ok {
		return
	}
	var err error
	var newStatus string
	switch action {
	case "start":
		if cont.Status == "Running" {
			util.Err(c, http.StatusConflict, "invalid_state", "container is already running")
			return
		}
		err = s.Runtime.Start(c.Request.Context(), cont.RuntimeID)
		newStatus = "Running"
	case "stop":
		err = s.Runtime.Stop(c.Request.Context(), cont.RuntimeID)
		newStatus = "Stopped"
	case "restart":
		err = s.Runtime.Restart(c.Request.Context(), cont.RuntimeID)
		newStatus = "Running"
	}
	if err != nil {
		util.ErrInternal(c, err.Error())
		return
	}
	_ = s.DB.Model(cont).Update("status", newStatus).Error
	s.addLog(s.DB, cont.ID, "INFO", "container "+action+"ed")
	_ = s.DB.Where("id = ?", cont.ID).First(cont).Error
	util.OK(c, http.StatusOK, cont)
}
func (s *Service) Start(c *gin.Context)   { s.lifecycle(c, "start") }
func (s *Service) Stop(c *gin.Context)    { s.lifecycle(c, "stop") }
func (s *Service) Restart(c *gin.Context) { s.lifecycle(c, "restart") }

func (s *Service) Delete(c *gin.Context) {
	cont, ok := s.getOwned(c, c.Param("id"))
	if !ok {
		return
	}
	if cont.RuntimeID != "" {
		_ = s.Runtime.Delete(c.Request.Context(), cont.RuntimeID)
	}
	_ = s.DB.Model(cont).Update("status", "Terminated").Error
	// Hard delete after termination (logs cascade)
	_ = s.DB.Delete(cont).Error
	util.OK(c, http.StatusOK, gin.H{"message": "container deleted", "id": cont.ID})
}

func (s *Service) Logs(c *gin.Context) {
	cont, ok := s.getOwned(c, c.Param("id"))
	if !ok {
		return
	}
	// Prefer runtime logs when available, fall back to DB logs.
	if lines, err := s.Runtime.Logs(c.Request.Context(), cont.RuntimeID); err == nil && len(lines) > 0 && s.Runtime.Name() == "docker" {
		util.OK(c, http.StatusOK, gin.H{"container_id": cont.ID, "runtime": s.Runtime.Name(), "logs": lines})
		return
	}
	var rows []models.ContainerLog
	_ = s.DB.Where("container_id = ?", cont.ID).Order("created_at ASC").Limit(200).Find(&rows).Error
	lines := []string{}
	for _, r := range rows {
		lines = append(lines, r.CreatedAt.Format(time.RFC3339)+" ["+r.LogLevel+"] "+r.Message)
	}
	// Also include simulated runtime lines
	if sim, err := s.Runtime.Logs(c.Request.Context(), cont.RuntimeID); err == nil {
		lines = append(lines, sim...)
	}
	util.OK(c, http.StatusOK, gin.H{"container_id": cont.ID, "runtime": s.Runtime.Name(), "logs": lines})
}

func (s *Service) Usage(c *gin.Context) {
	cont, ok := s.getOwned(c, c.Param("id"))
	if !ok {
		return
	}
	cpu, mem, err := s.Runtime.Usage(c.Request.Context(), cont.RuntimeID)
	if err != nil {
		util.ErrInternal(c, err.Error())
		return
	}
	_ = s.DB.Create(&models.ContainerUsage{ID: util.NewID(), ContainerID: cont.ID, CPUUsage: cpu, MemoryUsage: mem, RecordedAt: time.Now().UTC()}).Error
	util.OK(c, http.StatusOK, gin.H{
		"container_id": cont.ID, "status": cont.Status, "runtime": s.Runtime.Name(),
		"cpu_usage": cpu, "memory_usage_mb": mem,
		"cpu_limit": cont.CPULimit, "memory_limit_mb": cont.MemoryLimit,
		"uptime_seconds": int64(time.Since(cont.CreatedAt).Seconds()),
		"port":           cont.PortMapping,
	})
}
