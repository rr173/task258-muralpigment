// 命令入口：古壁画颜料层覆盖关系复核台。
// 提供两种运行模式：
//   - 服务模式：--addr :端口 --db 路径，启动 /api HTTP 服务（JSON 复核接口 + 极简 Web 侧栏）。
//   - 自检模式：--smoke-test，真实创建项目→导入区域→录入层→登记特征→
//     建立接触关系→验证偏序→裁决→冻结版本→关闭并重开数据库验证持久化与重启恢复，最后以 0 退出。
package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	"task258-muralpigment/internal/httpapi"
	"task258-muralpigment/internal/model"
	"task258-muralpigment/internal/service"
	"task258-muralpigment/internal/store"
)

func main() {
	addr := flag.String("addr", ":8080", "HTTP 监听地址")
	dbPath := flag.String("db", "muralpigment.db", "SQLite 数据库路径")
	smoke := flag.Bool("smoke-test", false, "运行自检后退出，验证持久化与重启恢复")
	flag.Parse()

	if *smoke {
		if err := runSmokeTest(*dbPath); err != nil {
			log.Fatalf("smoke-test FAILED: %v", err)
		}
		fmt.Println("smoke-test PASSED")
		return
	}

	st, err := store.Open(*dbPath)
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer st.Close()

	svc := service.New(st)
	api := httpapi.New(svc)
	mux := api.Handler() // 已包含 /api/*、/ui 与根路径 JSON 端点清单。

	server := &http.Server{Addr: *addr, Handler: mux}
	fmt.Printf("task258-muralpigment listening on %s (db=%s)\n", *addr, *dbPath)
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("server: %v", err)
	}
}

// runSmokeTest 执行完整研究闭环并验证「关闭重开数据库」后的持久化恢复。
func runSmokeTest(dbPath string) error {
	_ = os.Remove(dbPath)
	_ = os.Remove(dbPath + "-wal")
	_ = os.Remove(dbPath + "-shm")

	st, err := store.Open(dbPath)
	if err != nil {
		return fmt.Errorf("open db: %w", err)
	}
	svc := service.New(st)

	// 1) 创建项目。
	proj, err := svc.CreateProject("北壁第3窟颜料层复核", "洞窟北壁-03")
	if err != nil {
		return fmt.Errorf("create project: %w", err)
	}

	// 2) 幂等导入区域（相同哈希第二次导入不应新增记录）。
	geom := `[[0,0],[10,0],[10,8],[0,8]]`
	reg, inserted, err := svc.ImportRegion(proj.ID, "区域A", "0-50um", geom)
	if err != nil {
		return fmt.Errorf("import region: %w", err)
	}
	if !inserted {
		return fmt.Errorf("first region import should be inserted")
	}
	reg2, inserted2, err := svc.ImportRegion(proj.ID, "区域A", "0-50um", geom)
	if err != nil {
		return fmt.Errorf("import region dup: %w", err)
	}
	if inserted2 || reg2.ID != reg.ID {
		return fmt.Errorf("duplicate region import must be idempotent")
	}
	if err := svc.MarkRegionLayered(reg.ID); err != nil {
		return fmt.Errorf("mark layered: %w", err)
	}

	// 3) 录入两层颜料，z_order 小者在上。
	upper, err := svc.AddStratum(reg.ID, "蓝色层", 0, 0, 12, "蓝", "石青", "硬边")
	if err != nil {
		return fmt.Errorf("add upper stratum: %w", err)
	}
	lower, err := svc.AddStratum(reg.ID, "清漆层", 1, 12, 20, "无色", "树脂清漆", "渐变")
	if err != nil {
		return fmt.Errorf("add lower stratum: %w", err)
	}

	// 4) 为两层登记元素特征（单位齐全）。上层含 Cu（石青），下层含 Polymer（清漆）。
	if _, err := svc.AddFeature(upper.ID, "Cu", 8.5, "%", "EDX"); err != nil {
		return fmt.Errorf("add feature upper: %w", err)
	}
	if _, err := svc.AddFeature(lower.ID, "Polymer", 12.0, "%", "FTIR"); err != nil {
		return fmt.Errorf("add feature lower: %w", err)
	}
	// 特征单位缺失应被拒绝。
	if _, err := svc.AddFeature(upper.ID, "Fe", 3.0, "", "EDX"); err == nil || !model.Is(err, model.ErrFeatureUnitMissing) {
		return fmt.Errorf("missing unit feature must be rejected")
	}

	// 5) 建立接触关系：上层覆盖下层（upper 覆盖 lower）。
	ctc, err := svc.CreateContact(reg.ID, upper.ID, lower.ID, model.ContactPending, "观测到清晰覆盖边")
	if err != nil {
		return fmt.Errorf("create contact: %w", err)
	}
	// 自环应被拒绝。
	if _, err := svc.CreateContact(reg.ID, upper.ID, upper.ID, model.ContactCovers, ""); err == nil || !model.Is(err, model.ErrContactSelfLoop) {
		return fmt.Errorf("self-loop contact must be rejected")
	}
	if err := svc.VerifyContact(ctc.ID, model.ContactCovers, "确认覆盖"); err != nil {
		return fmt.Errorf("verify contact: %w", err)
	}

	// 6) 验证覆盖偏序：不应成环、z_order 一致。
	rep, err := svc.VerifyRegionOrder(reg.ID)
	if err != nil {
		return fmt.Errorf("verify order: %w", err)
	}
	if rep.HasCycle || len(rep.SelfLoops) > 0 {
		return fmt.Errorf("unexpected cycle/self-loop in order report: %+v", rep)
	}
	if !rep.ZOrderConsistent {
		return fmt.Errorf("unexpected z_order inconsistency: %+v", rep)
	}
	if err := svc.MarkRegionReviewed(reg.ID); err != nil {
		return fmt.Errorf("mark reviewed: %w", err)
	}
	if err := svc.AdvanceProject(proj.ID); err != nil {
		return fmt.Errorf("advance to layering: %w", err)
	}
	if err := svc.AdvanceProject(proj.ID); err != nil {
		return fmt.Errorf("advance to reviewing: %w", err)
	}

	// 7) 创建草稿版本并对两层裁决。
	ver, err := svc.CreateVersion(proj.ID, "解释v1")
	if err != nil {
		return fmt.Errorf("create version: %w", err)
	}
	adjU, err := svc.AdjudicateStratum(upper.ID, ver.ID)
	if err != nil {
		return fmt.Errorf("adjudicate upper: %w", err)
	}
	if adjU.Decision.Kind != model.KindOriginal {
		return fmt.Errorf("upper should be adjudicated original, got %s", adjU.Decision.Kind)
	}
	adjL, err := svc.AdjudicateStratum(lower.ID, ver.ID)
	if err != nil {
		return fmt.Errorf("adjudicate lower: %w", err)
	}
	if adjL.Decision.Kind != model.KindRepair {
		return fmt.Errorf("lower should be adjudicated repair, got %s", adjL.Decision.Kind)
	}

	// 8) 冻结版本（不可变快照）。
	if err := svc.FreezeVersion(ver.ID); err != nil {
		return fmt.Errorf("freeze version: %w", err)
	}
	// 冻结后再裁决应被拒绝（版本非草稿）。
	if _, err := svc.AdjudicateStratum(upper.ID, ver.ID); err == nil || !model.Is(err, model.ErrVersionNotDraft) {
		return fmt.Errorf("adjudication on frozen version must be rejected")
	}

	// 9) 关闭数据库，再重新打开，验证持久化与重启恢复。
	st.Close()

	st2, err := store.Open(dbPath)
	if err != nil {
		return fmt.Errorf("reopen db: %w", err)
	}
	defer st2.Close()
	svc2 := service.New(st2)

	p2, err := svc2.GetProject(proj.ID)
	if err != nil {
		return fmt.Errorf("reopen get project: %w", err)
	}
	if p2.Status != model.ProjectReviewing {
		return fmt.Errorf("reopened project status mismatch: %s", p2.Status)
	}
	regs, err := svc2.ListRegions(proj.ID)
	if err != nil {
		return fmt.Errorf("reopen list regions: %w", err)
	}
	if len(regs) != 1 {
		return fmt.Errorf("reopened region count mismatch: %d", len(regs))
	}
	strata, err := svc2.ListStrata(reg.ID)
	if err != nil {
		return fmt.Errorf("reopen list strata: %w", err)
	}
	if len(strata) != 2 {
		return fmt.Errorf("reopened stratum count mismatch: %d", len(strata))
	}
	for _, s := range strata {
		if !s.Adjudicated {
			return fmt.Errorf("reopened stratum %s not adjudicated", s.ID)
		}
	}
	vers, err := svc2.ListVersions(proj.ID)
	if err != nil {
		return fmt.Errorf("reopen list versions: %w", err)
	}
	if len(vers) != 1 || vers[0].Status != model.VersionFrozen || vers[0].Snapshot == "" {
		return fmt.Errorf("reopened version not frozen/snapshotted: %+v", vers)
	}
	return nil
}
