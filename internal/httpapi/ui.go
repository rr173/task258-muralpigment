package httpapi

import (
	"net/http"
)

// uiHTML 是一个极简的截面层序 + 证据侧栏页面（纯 Go 内嵌字符串，无前端框架/Node）。
// 它通过 fetch 调用 /api 接口展示项目与区域层序，满足「全栈 Web 应用」形态。
const uiHTML = `<!doctype html>
<html lang="zh">
<head>
<meta charset="utf-8">
<title>古壁画颜料层覆盖关系复核台</title>
<style>
  body{font-family:-apple-system,Segoe UI,Roboto,Helvetica,Arial,sans-serif;margin:0;background:#f5f1e8;color:#2c2418}
  header{background:#5a3e2b;color:#fff;padding:12px 20px}
  .wrap{display:flex;height:calc(100vh - 52px)}
  #list{width:320px;overflow:auto;border-right:1px solid #d8cdb8;padding:10px;background:#efe7d6}
  #detail{flex:1;overflow:auto;padding:16px}
  .item{padding:8px 10px;margin:6px 0;border-radius:6px;background:#fff;cursor:pointer;border:1px solid #e0d5bf}
  .item:hover{background:#fbf6ea}
  .layer{border-left:4px solid #8a6d3b;padding:4px 8px;margin:4px 0;background:#fff}
  .tag{display:inline-block;font-size:12px;padding:1px 6px;border-radius:4px;background:#e7dcc4;margin-left:6px}
  h3{margin:14px 0 6px}
  code{background:#ece3d0;padding:1px 5px;border-radius:4px}
</style>
</head>
<body>
<header>古壁画颜料层覆盖关系复核台 · 截面层序与证据侧栏</header>
<div class="wrap">
  <div id="list"><h3>研究项目</h3><div id="projects"></div></div>
  <div id="detail"><p>从左侧选择一个项目查看截面层序。</p></div>
</div>
<script>
async function load(){
  const r=await fetch('/api/projects');const d=await r.json();
  const box=document.getElementById('projects');box.innerHTML='';
  for(const p of d.projects||[]){
    const el=document.createElement('div');el.className='item';
    el.innerHTML='<b>'+p.name+'</b><span class="tag">'+p.status+'</span><br><small>'+(p.wall_site||'')+'</small>';
    el.onclick=()=>showProject(p.id);box.appendChild(el);
  }
}
async function showProject(pid){
  const rr=await fetch('/api/projects/'+pid+'/regions');const rd=await rr.json();
  let html='<h2>截面区域与层序</h2>';
  for(const reg of rd.regions||[]){
    html+='<h3>'+reg.label+' <span class="tag">'+reg.status+'</span></h3>';
    const sr=await fetch('/api/regions/'+reg.id+'/strata');const sd=await sr.json();
    for(const s of sd.strata||[]){
      html+='<div class="layer">'+s.label+' · '+s.color+' · '+s.material+
        ' <span class="tag">'+s.kind+'</span> <small>z='+s.z_order+'</small></div>';
    }
  }
  document.getElementById('detail').innerHTML=html;
}
load();
</script>
</body>
</html>`

// handleUI 返回内嵌的极简 Web 侧栏页面。
func (a *API) handleUI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(uiHTML))
}
