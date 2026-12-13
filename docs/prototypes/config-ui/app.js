'use strict';

/* 仅在内存中运行的设计原型。所有配置、模型与检测结果都是演示数据。 */
const $ = id => document.getElementById(id);
const clone = value => JSON.parse(JSON.stringify(value));
const equal = (a, b) => JSON.stringify(a) === JSON.stringify(b);
const esc = value => String(value ?? '').replace(/[&<>"']/g, c => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
const icon = name => `<svg aria-hidden="true"><use href="#i-${name}"/></svg>`;
const fieldId = path => path.replaceAll('.', '-');
let serial = 0;
const uid = prefix => `${prefix}-${++serial}`;
const LEVELS = [{key:'senior',label:'资深'},{key:'mid',label:'中级'},{key:'junior',label:'初级'},{key:'temp',label:'临时'}];
const EFFORTS = [['none','不指定'],['low','低'],['medium','中'],['high','高']];
const AGENTS = {claude:'Claude Code',codex:'Codex',pi:'Pi',omp:'OMP'};
const AGENT_SHORT = {claude:'Claude',codex:'Codex',pi:'Pi',omp:'OMP'};
// 清单用于展示选择行为，不能据此判断本机安装、授权或模型可用性。
const MODEL_EXAMPLES = {
  claude: [['opus','Opus'],['sonnet','Sonnet']],
  codex: [['gpt-5.4','GPT-5.4'],['gpt-5.3-codex','GPT-5.3 Codex']],
  pi: [['anthropic/claude-sonnet-4-6','Claude Sonnet 4.6'],['openai/gpt-5.4','GPT-5.4']],
  omp: [['magpie/deepseek/deepseek-reasoner','DeepSeek Reasoner'],['magpie/deepseek/deepseek-flash','DeepSeek Flash']]
};
const TIMEOUTS = [
  {key:'start_ready_s',label:'启动就绪',hint:'等待新成员准备好',min:5,max:600,value:60},
  {key:'send_confirm_s',label:'投递确认',hint:'等待成员开始处理任务',min:3,max:300,value:15},
  {key:'status_wait_s',label:'状态等待',hint:'未指定等待时长时使用',min:5,max:3600,value:120},
  {key:'herdr_cmd_s',label:'Herdr 命令',hint:'单次命令的时间上限',min:3,max:300,value:15}
];
const CLAUDE_MODES = [['bypassPermissions','跳过审批'],['auto','自动审批'],['acceptEdits','自动允许编辑'],['dontAsk','拒绝未授权操作'],['manual','手动审批'],['plan','只读计划']];
const SANDBOXES = [['workspace-write','工作区可写'],['read-only','只读'],['danger-full-access','不限制']];
const APPROVALS = [['never','不询问'],['on-request','按需询问']];
const OMP_MODES = [['yolo','自动放行'],['write','自动允许写入'],['always-ask-cached','询问并记住'],['always-ask','每次询问']];
const PERMISSION_DEFAULTS = {
  claude:{mode:'bypassPermissions',guard:true},
  codex:{sandbox:'workspace-write',approval:'never',network_access:true},
  pi:{approve:true,guard:true},
  omp:{approval_mode:'yolo',guard:true}
};
const defaultPermissions = agent => clone(PERMISSION_DEFAULTS[agent]);
const candidate = (agent = 'claude', effort = 'none', model = '') => ({uid:uid('model'),agent,model,effort,permissions:defaultPermissions(agent)});
const BUILTIN_EMPLOYEES = [
  {uid:'employee-artist',builtin:'artist',key:'artist',label:'画家',description:'生成图片素材。',agent:'codex',model:'',effort:'none',permissions:defaultPermissions('codex')}
];
const DEFAULT_CONFIG = {
  default_level:'mid',
  levels:Object.fromEntries(LEVELS.map(l => [l.key,[candidate()]])),
  employees:clone(BUILTIN_EMPLOYEES),
  timeouts:Object.fromEntries(TIMEOUTS.map(t => [t.key,t.value]))
};
const EXAMPLE_CONFIG = clone(DEFAULT_CONFIG);
EXAMPLE_CONFIG.levels = {
  senior:[candidate('omp','high'),candidate('claude','high')],
  mid:[candidate('omp','high')],junior:[candidate('omp','low')],temp:[candidate('omp','low')]
};
let saved = {config:clone(EXAMPLE_CONFIG),rules:clone(RULE_DEFAULTS)};
let draft = clone(saved);
const ui = {
  scenario:'normal',recovered:false,legacyDismissed:false,hasSaved:false,
  expanded:new Set(),accessExpanded:new Set(),touched:new Set(),showAllErrors:false,
  rule:'skill',view:'edit',editorPositions:{},model:null,modelOptions:[],activeOption:0,
  menuActions:[],confirm:null,undo:null,toastTimer:null,drag:null
};

function exportCandidate(c) { return {agent:c.agent,model:c.model,effort:c.effort,permissions:clone(c.permissions ?? null)}; }
function exportEmployee(e) {
  // 稳定内置身份与可编辑别名分开，避免改名后失去“不可删除”的约束。
  return {...(e.builtin ? {builtin:e.builtin} : {}),label:e.label,description:e.description,...exportCandidate(e)};
}
function employeeData(list) { return list.map(e => ({key:e.key,...exportEmployee(e)})); }
function dirtySections() {
  return {
    levels:draft.config.default_level !== saved.config.default_level || !equal(LEVELS.map(l => draft.config.levels[l.key].map(exportCandidate)),LEVELS.map(l => saved.config.levels[l.key].map(exportCandidate))),
    employees:!equal(employeeData(draft.config.employees),employeeData(saved.config.employees)),
    timeouts:!equal(draft.config.timeouts,saved.config.timeouts),rules:!equal(draft.rules,saved.rules)
  };
}
function isDirty() { return Object.values(dirtySections()).some(Boolean); }
function isLocked() { return ui.scenario === 'broken' && !ui.recovered; }
function setPath(path,value) {
  const keys = path.split('.');
  const leaf = keys.pop();
  keys.reduce((obj,key) => obj[key],draft.config)[leaf] = value;
}
function findCandidate(id) {
  return draft.config.employees.find(e => e.uid === id) || LEVELS.flatMap(l => draft.config.levels[l.key]).find(c => c.uid === id);
}
function permissionError(profile) {
  const defaults = PERMISSION_DEFAULTS[profile.agent], p = profile.permissions;
  if (!defaults || !p || Object.entries(defaults).some(([key,value]) => typeof p[key] !== typeof value)) return '权限配置不完整，请恢复默认。';
  const choices = profile.agent === 'claude' ? {mode:CLAUDE_MODES} : profile.agent === 'codex' ? {sandbox:SANDBOXES,approval:APPROVALS} : profile.agent === 'omp' ? {approval_mode:OMP_MODES} : {};
  return Object.entries(choices).some(([key,values]) => !values.some(([value]) => p[key] === value)) ? '权限选项无效，请恢复默认。' : null;
}
function validationErrors() {
  const errors = [];
  const add = (id,section,message,employee) => errors.push({id,section,message,employee});
  if (!LEVELS.some(l => l.key === draft.config.default_level)) add('default-level','levels','请选择默认等级');
  for (const l of LEVELS) {
    if (!draft.config.levels[l.key].length) add(`add-${l.key}`,'levels','至少保留一个候选');
  }
  for (const t of TIMEOUTS) {
    const value = draft.config.timeouts[t.key];
    if (!Number.isInteger(value) || value < t.min || value > t.max) add(fieldId(`timeouts.${t.key}`),'timeouts',`请输入 ${t.min}–${t.max} 的整数`);
  }
  for (const e of draft.config.employees) {
    if (!e.label.trim()) add(`${e.uid}-label`,'employees','填写员工名称',e.uid);
    else if (draft.config.employees.some(other => other.uid !== e.uid && other.label.trim() === e.label.trim())) add(`${e.uid}-label`,'employees','名称已被使用',e.uid);
    if (!/^[a-z][a-z0-9_-]{0,63}$/.test(e.key)) add(`${e.uid}-key`,'employees','小写字母开头，可含数字、_、-，最多 64 位',e.uid);
    else if (e.key === 'lead' || BUILTIN_EMPLOYEES.some(b => b.key === e.key && b.builtin !== e.builtin)) add(`${e.uid}-key`,'employees','此别名已保留，请换一个',e.uid);
    else if (draft.config.employees.some(other => other.uid !== e.uid && other.key === e.key)) add(`${e.uid}-key`,'employees','别名已被使用',e.uid);
  }
  for (const l of LEVELS) {
    for (const c of draft.config.levels[l.key]) {
      const message = permissionError(c);
      if (message) errors.push({id:`reset-access-${c.uid}`,section:'levels',message,candidate:c.uid});
    }
  }
  for (const e of draft.config.employees) {
    const message = permissionError(e);
    if (message) add(`reset-access-${e.uid}`,'employees',message,e.uid);
  }
  return errors;
}
function options(values,current) { return values.map(([value,label]) => `<option value="${esc(value)}"${value === current ? ' selected' : ''}>${esc(label)}</option>`).join(''); }
function moreButton(id,attribute,label) { return `<button id="${id}" class="icon-btn" ${attribute} aria-label="${esc(label)}" aria-haspopup="dialog">${icon('more')}</button>`; }
function modelName(c) { return !c.model ? 'CLI 默认' : (MODEL_EXAMPLES[c.agent]?.find(([id]) => id === c.model)?.[1] || c.model); }
function modelButton(c,label) {
  return `<button id="pick-${c.uid}" class="model-btn" data-model="${c.uid}" aria-haspopup="dialog" aria-label="${esc(label)}模型：${esc(AGENTS[c.agent])}，${esc(modelName(c))}" title="${esc(c.model || '使用 Agent 自身配置的默认模型')}"><span class="model-agent">${AGENT_SHORT[c.agent]}</span><span class="model-value">${esc(modelName(c))}</span>${icon('down')}</button>`;
}
function effortSelect(c,label) {
  return `<select id="effort-${c.uid}" class="effort-select" data-effort="${c.uid}" aria-label="${esc(label)}思考强度" title="思考强度；不指定表示使用 CLI 默认行为">${options(EFFORTS,c.effort)}</select>`;
}
function renderLevels() {
  $('default-level').value = draft.config.default_level;
  $('levels-list').innerHTML = LEVELS.map(l => `<div class="level-block">
    <div class="level-label"><div class="level-name">${l.label}<span class="default-mark" data-default="${l.key}"${draft.config.default_level !== l.key ? ' hidden' : ''}>默认</span></div><button id="add-${l.key}" class="text-btn" data-add-candidate="${l.key}" aria-label="给${l.label}等级添加候选">${icon('plus')}添加候选</button></div>
    <div class="candidate-list" data-level="${l.key}">${draft.config.levels[l.key].map((c,i) => `<div class="candidate-unit"><div class="candidate" data-candidate="${c.uid}" data-level="${l.key}"><span class="order" draggable="${draft.config.levels[l.key].length > 1}" data-drag="${c.uid}" title="候选 ${i + 1}，可拖动排序">${i + 1}</span>${modelButton(c,`${l.label}候选 ${i + 1}`)}${effortSelect(c,`${l.label}候选 ${i + 1}`)}<div class="candidate-tools"><button id="access-toggle-${c.uid}" class="icon-btn access-toggle" data-expand-access="${c.uid}" aria-label="${l.label}候选 ${i + 1}权限" title="配置权限" aria-expanded="${ui.accessExpanded.has(c.uid)}" aria-controls="access-detail-${c.uid}">${icon('shield')}</button>${moreButton(`more-${c.uid}`,`data-candidate-menu="${c.uid}" data-level="${l.key}"`,`${l.label}候选 ${i + 1}选项`)}</div></div><div id="access-detail-${c.uid}" class="candidate-access"${ui.accessExpanded.has(c.uid) ? '' : ' hidden'}>${renderAccess(c)}</div></div>`).join('')}</div>
  </div>`).join('');
}
function employeeField(e,key,label,extra = '') {
  const id = `${e.uid}-${key}`;
  return `<div class="field${key === 'description' ? ' field-wide' : ''}"><label for="${id}">${label}</label>${key === 'description' ? `<textarea id="${id}" class="input" data-employee="${e.uid}" data-field="${key}" placeholder="描述他们负责的工作" aria-describedby="error-${id}">${esc(e[key])}</textarea>` : `<input id="${id}" class="input${key === 'key' ? ' mono' : ''}" data-employee="${e.uid}" data-field="${key}" value="${esc(e[key])}" autocomplete="off" ${key === 'key' ? 'spellcheck="false"' : ''} aria-describedby="error-${id}${extra ? ` help-${id}` : ''}">`}<p id="error-${id}" class="field-error" data-error-for="${id}" hidden></p>${extra ? `<p id="help-${id}" class="field-help">${extra}</p>` : ''}</div>`;
}
function fixedMeta() {
  // 画师由 weeco 固定为 Codex + CLI 默认模型，等级与模型参数不适用。
  return `<span class="fixed-meta" title="画师固定使用 Codex 与 CLI 默认模型"><span class="fixed-tag">固定模型</span><span>Codex · CLI 默认 · 不指定</span></span>`;
}
function renderEmployees() {
  $('employees-list').innerHTML = draft.config.employees.map(e => `<article class="employee" id="row-${e.uid}">
    <div class="employee-header">
      <button id="edit-${e.uid}" class="employee-trigger" data-expand-employee="${e.uid}" aria-expanded="${ui.expanded.has(e.uid)}" aria-controls="detail-${e.uid}" aria-label="编辑${esc(e.label)}">${icon('right')}<span class="employee-identity"><span class="employee-name"><span id="name-${e.uid}">${esc(e.label || '未命名')}</span>${e.builtin ? '<span class="builtin" title="可编辑，不可删除">内置</span>' : ''}</span><span id="alias-${e.uid}" class="employee-alias">${esc(e.key)}</span></span></button>
      ${e.builtin === 'artist' ? fixedMeta() : modelButton(e,e.label) + effortSelect(e,e.label)}${moreButton(`more-${e.uid}`,`data-employee-menu="${e.uid}"`,`${e.label}选项`)}
    </div>
    <div id="detail-${e.uid}" class="employee-detail"${ui.expanded.has(e.uid) ? '' : ' hidden'}><div class="employee-fields">${employeeField(e,'label','名称')}${employeeField(e,'key','别名','用于按名字调用员工，需保持唯一。')}${employeeField(e,'description','职责')}</div>${e.builtin === 'artist' ? '<p class="field-help fixed-note">画师由 weeco 固定使用 Codex 与 CLI 默认模型；等级与模型不适用于画师。</p>' : ''}${renderAccess(e)}</div>
  </article>`).join('');
}
function permissionSelect(profile,key,label,values) {
  const id = `access-${profile.uid}-${key}`, current = profile.permissions?.[key];
  const missing = !values.some(([value]) => value === current);
  return `<div class="field"><label for="${id}">${label}</label><select id="${id}" data-access-profile="${profile.uid}" data-access-field="${key}">${missing ? '<option value="" disabled selected>未配置</option>' : ''}${options(values,current)}</select></div>`;
}
function permissionToggle(profile,key,label) {
  const id = `access-${profile.uid}-${key}`;
  return `<div class="toggle-field"><label for="${id}">${label}</label><input id="${id}" class="switch" type="checkbox" role="switch" data-access-profile="${profile.uid}" data-access-field="${key}"${profile.permissions?.[key] === true ? ' checked' : ''}></div>`;
}
function renderAccess(profile) {
  let fields = '';
  if (profile.agent === 'claude') fields = `<div class="field-wide">${permissionSelect(profile,'mode','权限模式',CLAUDE_MODES)}</div>`;
  if (profile.agent === 'codex') fields = `${permissionSelect(profile,'sandbox','沙箱',SANDBOXES)}${permissionSelect(profile,'approval','审批',APPROVALS)}<div class="field-wide">${permissionToggle(profile,'network_access','工作区沙箱内联网')}</div>`;
  if (profile.agent === 'pi') fields = `<div class="field-wide">${permissionToggle(profile,'approve','信任项目本地文件')}</div>`;
  if (profile.agent === 'omp') fields = `<div class="field-wide">${permissionSelect(profile,'approval_mode','审批模式',OMP_MODES)}</div>`;
  if (profile.agent !== 'codex') fields += `<div class="field-wide">${permissionToggle(profile,'guard','命令护栏（Bash）')}</div>`;
  return `<div id="access-panel-${profile.uid}" class="access-settings" data-permission-panel="${profile.uid}" tabindex="-1"><div class="access-heading"><h3>权限 <span>${AGENT_SHORT[profile.agent]}</span></h3><button id="reset-access-${profile.uid}" class="text-btn" data-reset-access="${profile.uid}" aria-label="恢复当前权限默认值">恢复默认</button></div><p id="error-reset-access-${profile.uid}" class="field-error" data-error-for="reset-access-${profile.uid}" data-error-always hidden></p><div class="permission-fields">${fields}<p id="access-notice-${profile.uid}" class="inline-notice" hidden></p></div></div>`;
}
function syncAccess() {
  document.querySelectorAll('[data-permission-panel]').forEach(panel => {
    const profile = findCandidate(panel.dataset.permissionPanel); if (!profile) return;
    const p = profile.permissions ?? {}, notice = $(`access-notice-${profile.uid}`);
    $(`reset-access-${profile.uid}`).disabled = equal(p,PERMISSION_DEFAULTS[profile.agent]);
    if (profile.agent === 'codex') {
      const applicable = p.sandbox === 'workspace-write';
      $(`access-${profile.uid}-network_access`).disabled = !applicable;
      notice.hidden = applicable && p.network_access === true;
      notice.textContent = applicable ? '已关闭联网，模型请求可能无法连接。' : '联网开关仅在工作区可写沙箱下生效。';
    } else {
      notice.hidden = p.guard !== false;
      notice.textContent = '关闭后，Bash 命令不再经过 weeco 护栏。';
    }
  });
  // 收起状态下也标出被改过的权限，避免只能靠展开发现。
  document.querySelectorAll('[data-expand-access]').forEach(btn => {
    const profile = findCandidate(btn.dataset.expandAccess); if (!profile) return;
    const custom = !equal(profile.permissions, PERMISSION_DEFAULTS[profile.agent]);
    btn.classList.toggle('custom', custom);
    btn.title = custom ? '权限已自定义' : '配置权限';
  });
}
function setAccessExpanded(id,expanded) {
  if (expanded) ui.accessExpanded.add(id); else ui.accessExpanded.delete(id);
  $(`access-toggle-${id}`)?.setAttribute('aria-expanded',String(expanded));
  if ($(`access-detail-${id}`)) $(`access-detail-${id}`).hidden = !expanded;
}
function resetAccess(id,opener) {
  const profile = findCandidate(id); if (!profile) return;
  confirmAction('恢复当前权限的默认值？','只修改权限，保留模型与其他资料。','恢复默认',() => {
    profile.permissions = defaultPermissions(profile.agent);
    $(`access-panel-${id}`).outerHTML = renderAccess(profile);
    syncState(); $(`access-panel-${id}`).focus({preventScroll:true});
    toast('默认权限已载入草稿');
  },opener);
}
function renderTimeouts() {
  $('timeouts-list').innerHTML = TIMEOUTS.map(t => {
    const path = `timeouts.${t.key}`, id = fieldId(path);
    return `<div class="settings-row"><div class="row-label"><label for="${id}">${t.label}</label><small>${t.hint}</small><span id="error-${id}" class="timeout-error" data-error-for="${id}" hidden></span></div><div class="timeout-value"><input id="${id}" class="input" type="number" inputmode="numeric" min="${t.min}" max="${t.max}" step="1" data-path="${path}" value="${draft.config.timeouts[t.key] ?? ''}" aria-describedby="error-${id}"><span>秒</span></div></div>`;
  }).join('');
}
// 只渲染规则文件用到的 Markdown 子集；原始 HTML 始终作为文本处理。
function inlineMarkdown(text) {
  return esc(text).replace(/`([^`]+)`/g,'<code>$1</code>').replace(/\*\*([^*]+)\*\*/g,'<strong>$1</strong>').replace(/\[([^\]]+)\]\(([^)]+)\)/g,(_,label,url) => {
    if (url === 'member-prompt.md') return `<a href="#rules" data-rule-link="member">${label}</a>`;
    if (/^https:\/\//i.test(url)) return `<a href="${url}" target="_blank" rel="noopener noreferrer">${label}</a>`;
    return label;
  });
}
function renderMarkdown(text) {
  const lines = text.replace(/\r\n/g,'\n').split('\n');
  const out = []; let code = null, list = null, front = false;
  const closeList = () => { if (list) { out.push(`</${list}>`); list = null; } };
  lines.forEach((line,i) => {
    if (i === 0 && line === '---') { front = true; code = []; return; }
    if (front) { if (line === '---') { out.push(`<pre>${esc(code.join('\n'))}</pre>`); front = false; code = null; } else code.push(line); return; }
    if (line.startsWith('```')) { closeList(); if (code !== null) { out.push(`<pre><code>${esc(code.join('\n'))}</code></pre>`); code = null; } else code = []; return; }
    if (code !== null) { code.push(line); return; }
    const heading = line.match(/^(#{1,4})\s+(.+)$/);
    const item = line.match(/^\s*(-|\d+\.)\s+(.+)$/);
    if (heading) { closeList(); const n = heading[1].length; out.push(`<h${n}>${inlineMarkdown(heading[2])}</h${n}>`); }
    else if (item) { const tag = item[1] === '-' ? 'ul' : 'ol'; if (list !== tag) { closeList(); list = tag; out.push(`<${tag}>`); } out.push(`<li>${inlineMarkdown(item[2])}</li>`); }
    else { closeList(); if (line.trim()) out.push(`<p>${inlineMarkdown(line)}</p>`); }
  });
  closeList(); if (code !== null) out.push(`<pre>${esc(code.join('\n'))}</pre>`);
  return out.join('');
}
function rememberEditor() {
  const textarea = $('rule-editor');
  ui.editorPositions[ui.rule] = {start:textarea.selectionStart,end:textarea.selectionEnd,scroll:textarea.scrollTop};
}
function renderRules() {
  const textarea = $('rule-editor');
  if (textarea.value !== draft.rules[ui.rule]) {
    textarea.value = draft.rules[ui.rule];
    const pos = ui.editorPositions[ui.rule];
    textarea.setSelectionRange(pos?.start || 0,pos?.end || 0);
    textarea.scrollTop = pos?.scroll || 0;
  }
  textarea.setAttribute('aria-label',`${ui.rule === 'skill' ? '负责人' : '成员'}规则内容`);
  textarea.hidden = ui.view !== 'edit';
  $('rule-preview').hidden = ui.view !== 'preview';
  if (ui.view === 'preview') $('rule-preview').innerHTML = renderMarkdown(draft.rules[ui.rule]);
  document.querySelectorAll('[data-rule]').forEach(btn => { const selected = btn.dataset.rule === ui.rule; btn.setAttribute('aria-selected',String(selected)); btn.tabIndex = selected ? 0 : -1; });
  document.querySelectorAll('[data-view]').forEach(btn => btn.setAttribute('aria-pressed',String(btn.dataset.view === ui.view)));
  $('rule-filename').textContent = ui.rule === 'skill' ? 'SKILL.md' : 'member-prompt.md';
  $('rule-stats').textContent = `${draft.rules[ui.rule].trimEnd().split('\n').length} 行`;
}
function renderBanner() {
  const box = $('scenario-banner');
  if (ui.scenario === 'legacy' && !ui.legacyDismissed) {
    box.hidden = false;
    box.innerHTML = `<div class="banner">${icon('alert')}<div class="banner-content"><strong>发现旧项目配置</strong><p>项目配置将停用，可将示例中的通用员工等级导入全局草稿。</p><div class="banner-actions"><button id="import-legacy" class="btn btn-outline">导入草稿</button><button id="dismiss-legacy" class="btn">忽略</button></div></div></div>`;
  } else if (ui.scenario === 'broken') {
    box.hidden = false;
    box.innerHTML = `<div class="banner${ui.recovered ? '' : ' error'}">${icon('alert')}<div class="banner-content"><strong>${ui.recovered ? '已载入默认配置' : '配置文件无法读取'}</strong><p>${ui.recovered ? '核对草稿后保存，完成修复演示。' : '示例文件含未知字段 strength。恢复默认后可继续编辑。'}</p><div class="banner-actions">${ui.recovered ? '' : '<button id="recover-config" class="btn btn-outline">使用默认配置</button>'}</div></div></div>`;
  } else { box.hidden = true; box.replaceChildren(); }
  $('settings-content').disabled = isLocked();
}
function syncState() {
  const dirty = dirtySections(), changed = Object.values(dirty).some(Boolean), errors = validationErrors();
  const status = $('save-status');
  status.textContent = isLocked() ? '等待修复' : errors.length ? `${errors.length} 处待修正` : changed ? '未保存' : ui.hasSaved ? '本页已保存' : '示例配置';
  status.dataset.state = errors.length || isLocked() ? 'error' : changed ? 'dirty' : 'clean';
  status.disabled = isLocked() || !errors.length;
  $('save-btn').disabled = isLocked() || Boolean(errors.length) || (!changed && !(ui.scenario === 'broken' && ui.recovered));
  $('discard-btn').hidden = !changed;
  const sectionOf = key => key === 'levels' || key === 'employees' ? 'staff' : key;
  document.querySelectorAll('[data-section]').forEach(link => {
    const section = link.dataset.section, hasError = errors.some(e => sectionOf(e.section) === section);
    const hasDirty = section === 'staff' ? dirty.levels || dirty.employees : dirty[section];
    const dot = link.querySelector('.nav-dot');
    dot.hidden = !hasDirty && !hasError;
    dot.classList.toggle('error',hasError);
    link.title = hasError ? '有待修正的内容' : hasDirty ? '有未保存的修改' : '';
  });
  document.querySelectorAll('[data-error-for]').forEach(node => {
    const id = node.dataset.errorFor, error = errors.find(e => e.id === id), visible = error && (node.hasAttribute('data-error-always') || ui.touched.has(id) || ui.showAllErrors);
    node.textContent = visible ? error.message : '';
    node.hidden = !visible;
    const input = $(id); if (input) input.setAttribute('aria-invalid',String(Boolean(visible)));
  });
  document.querySelectorAll('[data-default]').forEach(node => node.hidden = node.dataset.default !== draft.config.default_level);
  document.querySelectorAll('[data-rule]').forEach(btn => btn.querySelector('.file-dot').hidden = draft.rules[btn.dataset.rule] === saved.rules[btn.dataset.rule]);
  syncAccess();
}
function renderAll() {
  const focusId = document.activeElement?.id;
  renderLevels(); renderEmployees(); renderTimeouts(); renderRules(); renderBanner(); syncState();
  const target = $(focusId);
  if (target && !target.disabled && target.getClientRects().length) target.focus({preventScroll:true});
}
function focusFirstError() {
  const error = validationErrors()[0]; if (!error) return;
  ui.showAllErrors = true;
  if (error.employee) setEmployeeExpanded(error.employee,true);
  if (error.candidate) setAccessExpanded(error.candidate,true);
  syncState();
  const node = $(error.id); if (node) { node.focus({preventScroll:true}); node.scrollIntoView({block:'center',behavior:motionBehavior()}); }
}
function motionBehavior() { return matchMedia('(prefers-reduced-motion: reduce)').matches ? 'instant' : 'smooth'; }
function setEmployeeExpanded(id,expanded) {
  if (expanded) ui.expanded.add(id); else ui.expanded.delete(id);
  $(`edit-${id}`)?.setAttribute('aria-expanded',String(expanded));
  if ($(`detail-${id}`)) $(`detail-${id}`).hidden = !expanded;
}

/* 弹层只承载一次选择；关闭或 Esc 不改变草稿。 */
function showDialog(id,opener) {
  const dialog = $(id);
  dialog.returnFocus = (opener || document.activeElement)?.id;
  if (!dialog.open) dialog.showModal();
  return dialog;
}
function afterDialogClose(id,action) {
  const dialog = $(id);
  if (!dialog.open) { action(); return; }
  dialog.afterClose = action;
  dialog.close();
}
function placeFloating(dialog,anchor) {
  const rect = anchor.getBoundingClientRect();
  const width = dialog.getBoundingClientRect().width, height = dialog.getBoundingClientRect().height;
  const viewportWidth = document.documentElement.clientWidth, viewportHeight = window.innerHeight;
  const left = Math.max(16,Math.min(rect.right - width,viewportWidth - width - 16));
  const below = rect.bottom + 7;
  const top = below + height <= viewportHeight - 16 ? below : Math.max(16,Math.min(rect.top - height - 7,viewportHeight - height - 16));
  dialog.style.left = `${left}px`; dialog.style.top = `${top}px`;
}
function openMenu(anchor,items) {
  ui.menuActions = items;
  $('menu-items').innerHTML = items.map((item,i) => item.separator ? '<hr role="separator">' : `<button id="menu-option-${i}" class="menu-item${item.danger ? ' danger' : ''}" role="menuitem" data-menu-index="${i}"${item.disabled ? ' disabled' : ''}>${esc(item.label)}</button>`).join('');
  const dialog = showDialog('menu-dialog',anchor); placeFloating(dialog,anchor);
  dialog.querySelector('button:not(:disabled)')?.focus();
}
function confirmAction(title,body,label,action,opener) {
  $('confirm-title').textContent = title; $('confirm-body').textContent = body; $('confirm-apply').textContent = label;
  ui.confirm = action; showDialog('confirm-dialog',opener); $('confirm-cancel').focus();
}
function openModel(id,anchor) {
  const current = findCandidate(id); if (!current) return;
  ui.model = {id,agent:current.agent,anchor:anchor.id};
  $('model-search').value = '';
  $('agent-tabs').innerHTML = Object.entries(AGENT_SHORT).map(([key,name]) => `<button id="agent-${key}" class="agent-tab" role="tab" data-agent="${key}" aria-selected="${current.agent === key}" tabindex="${current.agent === key ? 0 : -1}" aria-controls="model-options">${name}</button>`).join('');
  renderModelOptions();
  const dialog = showDialog('model-dialog',anchor); placeFloating(dialog,anchor); $('model-search').focus();
}
function renderModelOptions() {
  if (!ui.model) return;
  const current = findCandidate(ui.model.id), query = $('model-search').value.trim(), lower = query.toLowerCase();
  const examples = ui.scenario === 'unavailable' ? [] : MODEL_EXAMPLES[ui.model.agent];
  let models = [['','CLI 默认'],...examples];
  if (current.model && current.agent === ui.model.agent && !models.some(([id]) => id === current.model)) models.push([current.model,current.model]);
  if (query) models = models.filter(([id,name]) => `${id} ${name}`.toLowerCase().includes(lower));
  ui.modelOptions = models.map(([id,name]) => ({id,name,custom:false}));
  if (query && !models.some(([id]) => id === query)) ui.modelOptions.unshift({id:query,name:`使用 ${query}`,custom:true});
  const currentIndex = !query && current.agent === ui.model.agent ? ui.modelOptions.findIndex(m => m.id === current.model) : 0;
  ui.activeOption = Math.max(0,currentIndex);
  $('model-options').innerHTML = ui.modelOptions.map((m,i) => `<button id="model-option-${i}" class="model-option${i === ui.activeOption ? ' is-active' : ''}" role="option" aria-selected="${current.agent === ui.model.agent && current.model === m.id}" data-model-option="${i}" tabindex="-1"><span class="model-option-label"><span>${esc(m.name)}</span>${m.custom ? '<small>自定义模型 ID</small>' : m.id && m.name !== m.id ? `<small>${esc(m.id)}</small>` : !m.id ? '<small>沿用 Agent 自身配置</small>' : ''}</span>${current.agent === ui.model.agent && current.model === m.id ? icon('check') : ''}</button>`).join('');
  $('model-search').setAttribute('aria-activedescendant',ui.modelOptions.length ? `model-option-${ui.activeOption}` : '');
  $('model-hint').textContent = ui.scenario === 'unavailable' ? '清单不可用（演示）· 可用 CLI 默认或手动输入' : '示例模型清单 · 未连接本机';
}
function selectModel(index) {
  const selected = ui.modelOptions[index], context = ui.model;
  if (!selected || !context) return;
  const current = findCandidate(context.id); if (!current) return;
  if (current.agent !== context.agent) {
    current._permissionCache ??= {};
    current._permissionCache[current.agent] = clone(current.permissions ?? null);
    current.permissions = clone(current._permissionCache[context.agent] ?? PERMISSION_DEFAULTS[context.agent]);
    current.agent = context.agent;
  }
  current.model = selected.id;
  $('model-dialog').close();
  renderLevels(); renderEmployees(); syncState();
  $(context.anchor)?.focus({preventScroll:true});
}
function moveCandidate(level,id,offset) {
  const list = draft.config.levels[level], index = list.findIndex(c => c.uid === id), next = index + offset;
  if (index < 0 || next < 0 || next >= list.length) return;
  [list[index],list[next]] = [list[next],list[index]];
  renderLevels(); syncState(); $(`more-${id}`)?.focus({preventScroll:true});
  toast(`已移至候选 ${next + 1}`);
}
function removeCandidate(level,id) {
  const list = draft.config.levels[level]; if (list.length <= 1) return;
  const index = list.findIndex(c => c.uid === id); if (index < 0) return;
  const [removed] = list.splice(index,1);
  renderLevels(); syncState(); $(`add-${level}`).focus({preventScroll:true});
  toast('已移除候选',() => { draft.config.levels[level].splice(Math.min(index,draft.config.levels[level].length),0,removed); renderLevels(); syncState(); $(`pick-${id}`).focus(); });
}
function addEmployee() {
  let n = 1;
  while (draft.config.employees.some(e => e.key === `staff${n}` || e.label === `新员工 ${n}`)) n++;
  const employee = {uid:uid('employee'),builtin:null,key:`staff${n}`,label:`新员工 ${n}`,description:'',agent:'claude',model:'',effort:'none',permissions:defaultPermissions('claude')};
  draft.config.employees.push(employee); ui.expanded.add(employee.uid);
  renderEmployees(); syncState();
  const input = $(`${employee.uid}-label`); input.focus(); input.select();
}
function removeEmployee(id) {
  const index = draft.config.employees.findIndex(e => e.uid === id), employee = draft.config.employees[index];
  if (!employee || employee.builtin) return;
  draft.config.employees.splice(index,1); ui.expanded.delete(id);
  renderEmployees(); syncState(); $('add-employee').focus({preventScroll:true});
  toast(`已移除 ${employee.label || '员工'}`,() => {
    draft.config.employees.splice(Math.min(index,draft.config.employees.length),0,employee);
    ui.expanded.add(id); renderEmployees(); syncState(); $(`edit-${id}`).focus();
  });
}
function requestReset(scope,opener,employeeId) {
  const titles = {levels:'通用员工等级',employees:'内置专业员工',timeouts:'超时',rules:ui.rule === 'skill' ? '负责人规则' : '成员规则',all:'全部配置'};
  const title = employeeId ? '这位员工' : titles[scope];
  const body = scope === 'all' ? '将重置全部配置和规则，并移除专业员工。修改先进入草稿。' : scope === 'employees' && !employeeId ? '只重置画家，保留其他专业员工。修改先进入草稿。' : '修改先进入草稿，保存后应用。';
  confirmAction(`恢复${title}的默认值？`,body,'恢复默认',() => {
    if (scope === 'levels') { draft.config.levels = clone(DEFAULT_CONFIG.levels); draft.config.default_level = DEFAULT_CONFIG.default_level; }
    if (scope === 'employees') {
      draft.config.employees = draft.config.employees.map(e => e.builtin && (!employeeId || e.uid === employeeId) ? clone(BUILTIN_EMPLOYEES.find(b => b.builtin === e.builtin)) : e);
    }
    if (scope === 'timeouts') draft.config.timeouts = clone(DEFAULT_CONFIG.timeouts);
    if (scope === 'rules') { draft.rules[ui.rule] = RULE_DEFAULTS[ui.rule]; delete ui.editorPositions[ui.rule]; }
    if (scope === 'all') { draft = {config:clone(DEFAULT_CONFIG),rules:clone(RULE_DEFAULTS)}; ui.expanded.clear(); ui.accessExpanded.clear(); ui.editorPositions = {}; }
    ui.undo = null; ui.touched.clear(); ui.showAllErrors = false; renderAll(); toast('默认值已载入草稿');
  },opener);
}
function saveDraft() {
  if (isLocked()) { toast('请先修复配置文件'); return; }
  if (validationErrors().length) {
    if ($('editor-dialog').open) afterDialogClose('editor-dialog',focusFirstError);
    else focusFirstError();
    return;
  }
  if (!isDirty() && !(ui.scenario === 'broken' && ui.recovered)) return;
  saved = clone(draft); ui.hasSaved = true; ui.undo = null; ui.touched.clear(); ui.showAllErrors = false;
  if (ui.scenario === 'broken') { ui.scenario = 'normal'; ui.recovered = false; $('scenario-select').value = 'normal'; renderBanner(); }
  syncState(); toast('已在本页保存 · 未写入磁盘');
}
function discardDraft() {
  confirmAction('放弃未保存的修改？','将回到本页上一次保存的内容。','放弃修改',() => {
    draft = clone(saved); ui.recovered = false; ui.undo = null; ui.touched.clear(); ui.showAllErrors = false; renderAll(); toast('已放弃修改');
  },$('discard-btn'));
}
function toast(message,undo = null) {
  clearTimeout(ui.toastTimer); ui.undo = undo;
  $('toast-message').textContent = message; $('toast-undo').hidden = !undo;
  const box = $('toast');
  if (box.matches(':popover-open')) box.hidePopover();
  box.showPopover();
  if (!undo) ui.toastTimer = setTimeout(() => box.hidePopover(),4000);
}
async function copyText(text,selectionNode) {
  try { await navigator.clipboard.writeText(text); toast('已复制'); }
  catch {
    if (selectionNode) { const range = document.createRange(); range.selectNodeContents(selectionNode); const selection = window.getSelection(); selection.removeAllRanges(); selection.addRange(range); }
    toast(selectionNode ? '复制未获允许，内容已选中，可手动复制' : '复制未获允许，请在编辑区手动复制');
  }
}

function importLegacy(opener) {
  const apply = () => {
    draft.config.levels = Object.fromEntries(LEVELS.map(l => [l.key,[candidate('claude',l.key === 'senior' ? 'high' : l.key === 'mid' ? 'medium' : 'low')]]));
    ui.legacyDismissed = true; renderLevels(); renderBanner(); syncState(); toast('示例等级已导入 · 旧配置缺少权限，已填入默认值');
  };
  if (dirtySections().levels) confirmAction('替换草稿中的通用员工等级？','当前通用员工的等级修改将被旧项目配置示例替换，其他设置保留。','导入草稿',apply,opener);
  else apply();
}
function recoverConfig(opener) {
  const apply = () => { draft.config = clone(DEFAULT_CONFIG); ui.recovered = true; ui.undo = null; ui.touched.clear(); renderAll(); toast('已载入默认配置，请核对后保存'); };
  if (isDirty()) confirmAction('使用默认配置修复？','将替换配置草稿，保留两份规则的修改。','载入默认',apply,opener);
  else apply();
}

/* 只在增删、排序和重置时重建对应列表；文字输入不重建输入节点。 */
document.addEventListener('click',event => {
  const button = event.target.closest('button');
  const link = event.target.closest('[data-rule-link]');
  if (link) { event.preventDefault(); rememberEditor(); ui.rule = link.dataset.ruleLink; renderRules(); return; }
  if (!button || button.disabled) return;
  if (button.dataset.close) { $(button.dataset.close).close(); return; }
  if (button.dataset.menuIndex !== undefined) {
    const item = ui.menuActions[Number(button.dataset.menuIndex)];
    afterDialogClose('menu-dialog',() => { if (item && !item.disabled) item.action(); }); return;
  }
  if (button.dataset.model) { openModel(button.dataset.model,button); return; }
  if (button.dataset.agent) {
    ui.model.agent = button.dataset.agent; $('model-search').value = '';
    document.querySelectorAll('[data-agent]').forEach(b => { const on = b === button; b.setAttribute('aria-selected',String(on)); b.tabIndex = on ? 0 : -1; });
    renderModelOptions(); return;
  }
  if (button.dataset.modelOption !== undefined) { selectModel(Number(button.dataset.modelOption)); return; }
  if (button.dataset.addCandidate) {
    const level = button.dataset.addCandidate, c = candidate(); draft.config.levels[level].push(c);
    renderLevels(); syncState(); openModel(c.uid,$(`pick-${c.uid}`)); return;
  }
  if (button.dataset.candidateMenu) {
    const level = button.dataset.level, id = button.dataset.candidateMenu, list = draft.config.levels[level], index = list.findIndex(c => c.uid === id);
    openMenu(button,[{label:'上移',disabled:index === 0,action:() => moveCandidate(level,id,-1)},{label:'下移',disabled:index === list.length - 1,action:() => moveCandidate(level,id,1)},{separator:true},{label:list.length === 1 ? '至少保留一个候选' : '移除候选',danger:true,disabled:list.length === 1,action:() => removeCandidate(level,id)}]); return;
  }
  if (button.dataset.expandAccess) { const id = button.dataset.expandAccess; setAccessExpanded(id,!ui.accessExpanded.has(id)); return; }
  if (button.dataset.resetAccess) { resetAccess(button.dataset.resetAccess,button); return; }
  if (button.dataset.expandEmployee) { const id = button.dataset.expandEmployee; setEmployeeExpanded(id,!ui.expanded.has(id)); return; }
  if (button.dataset.employeeMenu) {
    const employee = draft.config.employees.find(e => e.uid === button.dataset.employeeMenu);
    openMenu(button,employee.builtin ? [{label:'恢复默认',action:() => requestReset('employees',button,employee.uid)}] : [{label:'编辑资料',action:() => { setEmployeeExpanded(employee.uid,true); $(`${employee.uid}-label`).focus(); }},{label:'移除员工',danger:true,action:() => removeEmployee(employee.uid)}]); return;
  }
  if (button.hasAttribute('data-staff-menu')) { openMenu(button,[{label:'恢复通用员工等级默认',action:() => requestReset('levels',button)},{label:'恢复内置专业员工默认值',action:() => requestReset('employees',button)}]); return; }
  if (button.dataset.resetMenu) { const scope = button.dataset.resetMenu; openMenu(button,[{label:'恢复默认',action:() => requestReset(scope,button)}]); return; }
  if (button.dataset.rule) { rememberEditor(); ui.rule = button.dataset.rule; renderRules(); return; }
  if (button.dataset.view) { rememberEditor(); ui.view = button.dataset.view; renderRules(); return; }
  if (button.hasAttribute('data-prototype')) { showDialog('prototype-dialog',button); return; }
  switch (button.id) {
    case 'save-btn': saveDraft(); break;
    case 'save-status': focusFirstError(); break;
    case 'discard-btn': discardDraft(); break;
    case 'add-employee': addEmployee(); break;
    case 'global-more': openMenu(button,[{label:'恢复全部默认',action:() => requestReset('all',button)},{label:'外观与原型场景',action:() => showDialog('prototype-dialog',button)}]); break;
    case 'rules-more': openMenu(button,[{label:'复制内容',action:() => copyText(draft.rules[ui.rule])},{label:'恢复内置原文',disabled:draft.rules[ui.rule] === RULE_DEFAULTS[ui.rule],action:() => requestReset('rules',button)}]); break;
    case 'expand-editor': rememberEditor(); showDialog('editor-dialog',button); $('expanded-editor-host').append($('rules-editor')); button.hidden = true; (ui.view === 'edit' ? $('rule-editor') : $('rule-preview')).focus(); break;
    case 'confirm-apply': { const action = ui.confirm; ui.confirm = null; afterDialogClose('confirm-dialog',() => action?.()); break; }
    case 'toast-undo': { const action = ui.undo; ui.undo = null; $('toast').hidePopover(); action?.(); toast('已撤销'); break; }
    case 'toast-close': clearTimeout(ui.toastTimer); $('toast').hidePopover(); ui.undo = null; break;
    case 'import-legacy': importLegacy(button); break;
    case 'dismiss-legacy': ui.legacyDismissed = true; renderBanner(); break;
    case 'recover-config': recoverConfig(button); break;
  }
});
document.addEventListener('input',event => {
  const node = event.target;
  if (node.id === 'model-search') { renderModelOptions(); return; }
  if (node.id === 'rule-editor') { draft.rules[ui.rule] = node.value; $('rule-stats').textContent = `${node.value.trimEnd().split('\n').length} 行`; syncState(); return; }
  if (node.dataset.employee) {
    const employee = draft.config.employees.find(e => e.uid === node.dataset.employee); if (!employee) return;
    employee[node.dataset.field] = node.value;
    $(`name-${employee.uid}`).textContent = employee.label || '未命名'; $(`alias-${employee.uid}`).textContent = employee.key;
    $(`edit-${employee.uid}`).setAttribute('aria-label',`编辑${employee.label || '员工'}`); syncState(); return;
  }
  if (node.matches('input[type="number"][data-path]')) {
    setPath(node.dataset.path,node.value === '' ? null : Number(node.value)); ui.touched.add(node.id); syncState();
  }
});
document.addEventListener('change',event => {
  const node = event.target;
  if (node.dataset.accessProfile) {
    const profile = findCandidate(node.dataset.accessProfile);
    profile.permissions ??= {};
    profile.permissions[node.dataset.accessField] = node.type === 'checkbox' ? node.checked : node.value;
    syncState(); return;
  }
  if (node.dataset.effort) { findCandidate(node.dataset.effort).effort = node.value; syncState(); return; }
  if (node.dataset.path && (node.tagName === 'SELECT' || node.type === 'checkbox')) { setPath(node.dataset.path,node.type === 'checkbox' ? node.checked : node.value); syncState(); return; }
  if (node.id === 'theme-select') {
    if (node.value === 'system') delete document.documentElement.dataset.theme; else document.documentElement.dataset.theme = node.value;
    try { localStorage.setItem('weeco-prototype-theme',node.value); } catch { /* 外观记忆失败不影响编辑。 */ }
  }
  if (node.id === 'scenario-select') {
    ui.scenario = node.value; ui.recovered = false; ui.legacyDismissed = false; renderBanner(); syncState();
  }
});
document.addEventListener('focusout',event => {
  const node = event.target;
  if (node.dataset?.employee || node.matches?.('input[type="number"][data-path]')) { ui.touched.add(node.id); syncState(); }
});
document.addEventListener('keydown',event => {
  if (event.isComposing) return;
  if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === 's') {
    event.preventDefault();
    if (!document.querySelector('dialog[open]:not(#editor-dialog)')) saveDraft();
    return;
  }
  const tabs = event.target.closest('[role="tablist"]');
  if (tabs && ['ArrowLeft','ArrowRight','Home','End'].includes(event.key)) {
    const buttons = [...tabs.querySelectorAll('[role="tab"]')], index = buttons.indexOf(event.target);
    const next = event.key === 'Home' ? 0 : event.key === 'End' ? buttons.length - 1 : (index + (event.key === 'ArrowRight' ? 1 : -1) + buttons.length) % buttons.length;
    event.preventDefault(); buttons[next].click(); buttons[next].focus(); return;
  }
  if ($('model-dialog').open && (event.target.id === 'model-search' || event.target.closest('#model-options'))) {
    if (['ArrowDown','ArrowUp','Home','End'].includes(event.key)) {
      event.preventDefault(); const length = ui.modelOptions.length; if (!length) return;
      ui.activeOption = event.key === 'Home' ? 0 : event.key === 'End' ? length - 1 : (ui.activeOption + (event.key === 'ArrowDown' ? 1 : -1) + length) % length;
      document.querySelectorAll('[data-model-option]').forEach((node,i) => node.classList.toggle('is-active',i === ui.activeOption));
      $('model-search').setAttribute('aria-activedescendant',`model-option-${ui.activeOption}`); $(`model-option-${ui.activeOption}`).scrollIntoView({block:'nearest'});
    } else if (event.key === 'Enter') { event.preventDefault(); selectModel(ui.activeOption); }
  }
  if ($('menu-dialog').open && ['ArrowDown','ArrowUp','Home','End'].includes(event.key)) {
    const buttons = [...$('menu-dialog').querySelectorAll('button:not(:disabled)')], index = buttons.indexOf(document.activeElement);
    const next = event.key === 'Home' ? 0 : event.key === 'End' ? buttons.length - 1 : (index + (event.key === 'ArrowDown' ? 1 : -1) + buttons.length) % buttons.length;
    event.preventDefault(); buttons[next]?.focus();
  }
});
for (const dialog of document.querySelectorAll('dialog')) {
  dialog.addEventListener('click',event => {
    if (event.target !== dialog) return;
    const r = dialog.getBoundingClientRect();
    if (event.clientX < r.left || event.clientX > r.right || event.clientY < r.top || event.clientY > r.bottom) dialog.close();
  });
  dialog.addEventListener('close',() => {
    if (dialog.id === 'model-dialog') { ui.model = null; $('model-search').removeAttribute('aria-activedescendant'); }
    if (dialog.id === 'editor-dialog') { rememberEditor(); $('editor-home').append($('rules-editor')); $('expand-editor').hidden = false; }
    const target = $(dialog.returnFocus);
    if (target?.isConnected && !target.hidden && !target.disabled && ![...document.querySelectorAll('dialog[open]')].some(other => !other.contains(target))) target.focus({preventScroll:true});
    const action = dialog.afterClose; dialog.afterClose = null; action?.();
  });
}
$('levels-list').addEventListener('dragstart',event => {
  const handle = event.target.closest('[data-drag]'); if (!handle) return;
  const row = handle.closest('.candidate'); ui.drag = {id:handle.dataset.drag,level:row.dataset.level};
  event.dataTransfer.effectAllowed = 'move'; event.dataTransfer.setData('text/plain',ui.drag.id); row.classList.add('dragging');
});
$('levels-list').addEventListener('dragover',event => {
  const row = event.target.closest('.candidate');
  if (!ui.drag || !row || row.dataset.level !== ui.drag.level) return;
  event.preventDefault(); document.querySelectorAll('.drop-target').forEach(n => n.classList.remove('drop-target'));
  if (row.dataset.candidate !== ui.drag.id) row.classList.add('drop-target');
});
$('levels-list').addEventListener('drop',event => {
  const row = event.target.closest('.candidate');
  if (!ui.drag || !row || row.dataset.level !== ui.drag.level) return;
  event.preventDefault();
  const list = draft.config.levels[ui.drag.level], from = list.findIndex(c => c.uid === ui.drag.id), to = list.findIndex(c => c.uid === row.dataset.candidate);
  if (from !== to && from >= 0 && to >= 0) { const [moved] = list.splice(from,1); list.splice(to,0,moved); }
  ui.drag = null; renderLevels(); syncState();
});
$('levels-list').addEventListener('dragend',() => { ui.drag = null; document.querySelectorAll('.dragging,.drop-target').forEach(n => n.classList.remove('dragging','drop-target')); });
let scrollTick = false;
function updateNavigation() {
  const top = window.innerWidth <= 800 ? 150 : 120;
  let active = 'staff';
  for (const name of ['staff','timeouts','rules']) if ($(name).getBoundingClientRect().top <= top) active = name;
  if (window.innerHeight + window.scrollY >= document.documentElement.scrollHeight - 8) active = 'rules';
  document.querySelectorAll('[data-section]').forEach(link => { if (link.dataset.section === active) link.setAttribute('aria-current','location'); else link.removeAttribute('aria-current'); });
  scrollTick = false;
}
window.addEventListener('scroll',() => { if (!scrollTick) { scrollTick = true; requestAnimationFrame(updateNavigation); } },{passive:true});
window.addEventListener('resize',() => {
  for (const id of ['model-dialog','menu-dialog']) { const dialog = $(id); if (dialog.open) { const anchor = $(dialog.returnFocus); if (anchor) placeFloating(dialog,anchor); } }
});
window.addEventListener('beforeunload',event => { if (isDirty()) { event.preventDefault(); event.returnValue = ''; } });
try {
  const theme = localStorage.getItem('weeco-prototype-theme');
  if (['dark','light'].includes(theme)) { document.documentElement.dataset.theme = theme; $('theme-select').value = theme; }
} catch { /* 存储不可用时跟随系统。 */ }
if (!navigator.platform.toLowerCase().includes('mac')) document.querySelector('.shortcut').textContent = 'Ctrl S';
renderAll();
updateNavigation();
