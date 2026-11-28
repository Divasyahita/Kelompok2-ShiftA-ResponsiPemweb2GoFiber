/* PetCare — frontend (vanilla JS). Semua data & autentikasi lewat API Go Fiber di /api. */

/* ---------- Helpers ---------- */
const $ = (s, r = document) => r.querySelector(s);
const $$ = (s, r = document) => [...r.querySelectorAll(s)];
const esc = (s) => String(s ?? '').replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
const money = (n) => new Intl.NumberFormat('id-ID', { style: 'currency', currency: 'IDR', maximumFractionDigits: 0 }).format(Number(n || 0));
const date = (s) => (s ? new Date(String(s).slice(0, 10) + 'T00:00:00').toLocaleDateString('id-ID', { day: '2-digit', month: 'short', year: 'numeric' }) : '-');
// Tanggal lokal (bukan UTC) agar tidak mundur sehari saat dini hari.
const today = () => new Date(Date.now() - new Date().getTimezoneOffset() * 6e4).toISOString().slice(0, 10);
const reduceMotion = () => window.matchMedia('(prefers-reduced-motion: reduce)').matches;
const isMobile = () => window.matchMedia('(max-width: 900px)').matches;

const freshFilters = () => ({ booking: { status: '', dari: '', sampai: '' }, riwayat: { dari: '', sampai: '' } });
const state = {
  token: localStorage.getItem('petcare_token') || '',
  user: JSON.parse(localStorage.getItem('petcare_user') || 'null'),
  page: 'dashboard',
  cache: {},
  collapsed: localStorage.getItem('petcare_sb') === '1',
  petView: localStorage.getItem('petcare_view') || 'cards',
  filters: freshFilters(),
};
const admin = () => state.user?.role === 'admin';
let loadSeq = 0;

async function api(path, opts = {}) {
  const h = { 'Content-Type': 'application/json', ...(state.token ? { Authorization: 'Bearer ' + state.token } : {}) };
  let r;
  try { r = await fetch('/api' + path, { ...opts, headers: { ...h, ...opts.headers } }); }
  catch { throw new Error('Tidak dapat terhubung ke server. Periksa koneksi Anda.'); }
  let j = {};
  try { j = await r.json(); } catch {}
  if (r.status === 401 && state.token && !path.startsWith('/auth/login')) { logout(); toast('Sesi berakhir. Silakan masuk kembali.', true); throw new Error(j.pesan || 'Sesi berakhir.'); }
  if (!r.ok) {
    const first = j.errors && Object.values(j.errors)[0];
    throw new Error(first || j.pesan || 'Permintaan gagal.');
  }
  return j;
}

/* ---------- Ikon: Lucide (UI) + 3D (hewan & dekorasi) ---------- */
const icon = (name, size = 17) => `<i data-lucide="${name}"${size ? ` width="${size}" height="${size}"` : ''}></i>`;
function icons() { if (window.lucide) lucide.createIcons({ attrs: { 'stroke-width': 1.8 } }); }

const A3 = '/assets/3d/';
const i3 = (f, s = 40, c = '') => `<img class="i3d ${c}" src="${A3}${f}_3d.png" width="${s}" height="${s}" alt="" decoding="async" draggable="false">`;
const SPECIES = [
  [/kucing|cat|anggora|persia/i, 'cat_face', '#ffe8d6'], [/anjing|dog|puppy/i, 'dog_face', '#fdf0c9'],
  [/kelinci|rabbit/i, 'rabbit_face', '#ffe3ee'], [/hamster/i, 'hamster', '#fff0d0'],
  [/burung|bird|lovebird|parkit|kenari|beo/i, 'parrot', '#dcf5ee'], [/ikan|fish/i, 'fish', '#dcefff'],
  [/kura|turtle|penyu/i, 'turtle', '#e0f5dc'], [/landak|hedgehog/i, 'hedgehog', '#f1e6da'],
  [/kuda|horse/i, 'horse_face', '#f4e5d5'], [/rubah|fox/i, 'fox', '#ffe6d2'],
];
const spec = (n) => { const s = SPECIES.find((x) => x[0].test(n || '')); return s ? { f: s[1], t: s[2] } : { f: 'paw_prints', t: '#fff3cf' }; };
const petImg = (jenis, s = 40, c = '') => i3(spec(jenis).f, s, c);
const SERVICES = [
  [/mandi|grooming|spa|pembersihan/i, 'bathtub', '#dcefff'], [/nutrisi|makan/i, 'bone', '#ffe0cc'],
  [/vaksin|suntik|imun/i, 'syringe', '#ffe3ee'],
  [/pemeriksaan|periksa|konsul|kesehatan|dokter|check/i, 'stethoscope', '#dff5ee'], [/kuku|gunting|potong|cukur|trim/i, 'scissors', '#fdf0c9'],
  [/obat|terapi|cacing/i, 'pill', '#f1e6ff'], [/inap|hotel|rawat|boarding|penitip/i, 'hospital', '#ffe8d6'],
];
const svc = (n) => { const s = SERVICES.find((x) => x[0].test(n || '')); return s ? { f: s[1], t: s[2] } : { f: 'sparkles', t: '#fff3cf' }; };

/* ---------- Toast, modal, konfirmasi ---------- */
function toast(msg, err = false) {
  const n = document.createElement('div');
  n.className = 'toast' + (err ? ' err' : '');
  n.setAttribute('role', err ? 'alert' : 'status');
  n.innerHTML = `${icon(err ? 'alert-circle' : 'check-circle', 18)}<span>${esc(msg)}</span>`;
  $('#toast-root').append(n);
  icons();
  setTimeout(() => { n.classList.add('out'); setTimeout(() => n.remove(), 260); }, err ? 4800 : 3000);
}

function closeModal(back) {
  if (!back || back.dataset.closing) return;
  back.dataset.closing = '1';
  back.classList.add('out');
  setTimeout(() => { back.remove(); if (!$('.modal-backdrop')) document.body.classList.remove('lock'); }, 160);
}
function openBackdrop(inner) {
  const back = document.createElement('div');
  back.className = 'modal-backdrop';
  back.innerHTML = inner;
  document.body.append(back);
  document.body.classList.add('lock');
  icons();
  back.addEventListener('mousedown', (e) => { if (e.target === back) closeModal(back); });
  return back;
}

function modal(title, body, submit, label = 'Simpan', opts = {}) {
  const back = openBackdrop(`<div class="modal ${opts.wide ? 'wide' : ''}" role="dialog" aria-modal="true" aria-label="${esc(title)}">
    <div class="modal-head"><h3>${title}</h3><button class="icon-btn" data-close aria-label="Tutup">${icon('x')}</button></div>
    <form id="modal-form"><div class="modal-content">${body}</div>
    <div class="modal-foot"><button type="button" class="btn outline" data-close>Batal</button><button class="btn" type="submit">${label}</button></div></form></div>`);
  $$('[data-close]', back).forEach((x) => (x.onclick = () => closeModal(back)));
  const form = $('form', back);
  setTimeout(() => form.querySelector('input:not([type=hidden]),select,textarea')?.focus(), 60);
  form.onsubmit = async (e) => {
    e.preventDefault();
    const btn = $('[type=submit]', form);
    if (btn.disabled) return;
    const old = btn.innerHTML;
    btn.disabled = true; btn.textContent = 'Menyimpan…';
    const v = Object.fromEntries(new FormData(form));
    try {
      await submit(v);
      closeModal(back);
      toast(opts.success || 'Data berhasil disimpan.');
      loadPage();
    } catch (x) { toast(x.message, true); btn.disabled = false; btn.innerHTML = old; icons(); }
  };
  return back;
}

function viewModal(title, html, wide = false) {
  const back = openBackdrop(`<div class="modal ${wide ? 'wide' : ''}" role="dialog" aria-modal="true" aria-label="${esc(title)}">
    <div class="modal-head"><h3>${title}</h3><button class="icon-btn" data-close aria-label="Tutup">${icon('x')}</button></div>
    <div class="modal-content">${html}</div><div class="modal-foot"><button class="btn light" data-close>Tutup</button></div></div>`);
  $$('[data-close]', back).forEach((x) => (x.onclick = () => closeModal(back)));
  return back;
}

function ask(title, msg, label = 'Hapus', danger = true) {
  return new Promise((resolve) => {
    const back = openBackdrop(`<div class="modal small" role="alertdialog" aria-modal="true"><div class="confirm-body">${i3(danger ? 'cat_face' : 'sparkles', 72, 'float')}<h3>${esc(title)}</h3><p>${esc(msg)}</p></div>
      <div class="modal-foot center"><button class="btn outline" data-n>Batal</button><button class="btn ${danger ? 'danger-solid' : ''}" data-y>${esc(label)}</button></div></div>`);
    const done = (v) => { closeModal(back); resolve(v); };
    $('[data-n]', back).onclick = () => done(false);
    $('[data-y]', back).onclick = () => done(true);
    back.addEventListener('mousedown', (e) => { if (e.target === back) resolve(false); });
    $('[data-n]', back).focus();
  });
}

/* ---------- Sesi ---------- */
function setSession(data) {
  state.token = data.token; state.user = data.user;
  localStorage.setItem('petcare_token', state.token);
  localStorage.setItem('petcare_user', JSON.stringify(state.user));
  state.page = 'dashboard';
  render();
}
function logout() {
  state.token = ''; state.user = null; state.cache = {}; state.filters = freshFilters();
  localStorage.removeItem('petcare_token'); localStorage.removeItem('petcare_user');
  render();
}

/* ---------- Shell (sidebar + topbar) ---------- */
function navItems() {
  return admin()
    ? [['dashboard', 'layout-dashboard', 'Dashboard'], ['pelanggan', 'users', 'Pelanggan'], ['hewan', 'paw-print', 'Data Hewan'], ['jenis', 'tags', 'Jenis Hewan'], ['layanan', 'stethoscope', 'Layanan'], ['booking', 'calendar-check', 'Booking'], ['riwayat', 'clipboard-list', 'Riwayat Perawatan']]
    : [['dashboard', 'layout-dashboard', 'Dashboard'], ['profil', 'user-round', 'Profil Saya'], ['hewan', 'paw-print', 'Hewan Saya'], ['layanan', 'stethoscope', 'Daftar Layanan'], ['booking', 'calendar-check', 'Booking Saya'], ['riwayat', 'clipboard-list', 'Riwayat Perawatan']];
}
const titles = () => ({ dashboard: 'Dashboard', pelanggan: 'Data Pelanggan', hewan: admin() ? 'Data Hewan' : 'Hewan Saya', jenis: 'Jenis Hewan', layanan: admin() ? 'Kelola Layanan' : 'Daftar Layanan', booking: admin() ? 'Kelola Booking' : 'Booking Saya', riwayat: 'Riwayat Perawatan', profil: 'Profil Saya' });
const subtitles = () => ({
  dashboard: 'Ringkasan aktivitas terbaru', pelanggan: 'Pemilik hewan yang terdaftar', hewan: admin() ? 'Seluruh hewan dari semua pelanggan' : 'Hewan peliharaan yang Anda daftarkan',
  jenis: 'Kategori hewan yang dilayani', layanan: admin() ? 'Atur layanan, harga, dan ketersediaan' : 'Pilih perawatan untuk hewan Anda', booking: admin() ? 'Konfirmasi dan pantau permintaan' : 'Jadwal dan status booking Anda',
  riwayat: 'Catatan perawatan yang sudah dilakukan', profil: 'Informasi akun Anda',
});
const avatarHTML = () => (state.user?.foto_profil ? `<img src="/uploads/${encodeURIComponent(state.user.foto_profil)}" alt="Foto profil">` : esc((state.user?.nama || 'U').charAt(0).toUpperCase()));

function shell() {
  const nav = navItems();
  return `<div class="layout ${state.collapsed ? 'sidebar-collapsed' : ''}" id="layout">
    <div class="sidebar-overlay" id="sidebar-overlay"></div>
    <aside class="sidebar" id="sidebar" aria-label="Menu utama"><div class="sidebar-in">
      <div class="side-head"><div class="brand"><div class="brand-mark">${i3('paw_prints', 28)}</div><div>PetCare<small>ANIMAL CARE SYSTEM</small></div></div>
        <button class="icon-btn side-close" id="side-close" aria-label="Tutup menu">${icon('x')}</button></div>
      <div class="nav-label">MENU UTAMA</div>
      <nav class="nav">${nav.map(([id, ic, label]) => `<button data-page="${id}" class="${state.page === id ? 'active' : ''}">${icon(ic, 18)}<span>${label}</span></button>`).join('')}</nav>
      <div class="side-promo">${i3('teddy_bear', 42, 'float')}<div><b>Sayangi si berbulu</b>Rawat rutin, hidup lebih sehat.</div></div>
      <div class="side-bottom"><div class="user-chip"><div class="avatar">${avatarHTML()}</div><div style="min-width:0"><b>${esc(state.user?.nama || 'Pengguna')}</b><small>${admin() ? 'Administrator' : 'Pelanggan'}</small></div></div>
        <button class="logout" id="logout">${icon('log-out')} Keluar</button></div>
    </div></aside>
    <main class="main">
      <header class="topbar"><div class="topbar-left"><button class="mobile-menu" id="mobile-menu" aria-label="Buka atau tutup menu" aria-controls="sidebar">${icon('panel-left', 20)}</button>
        <div><h1 id="page-title"></h1><p id="page-sub"></p></div></div>
        <div class="topright"><div class="date-chip">${icon('calendar-days')}<span>${new Date().toLocaleDateString('id-ID', { weekday: 'long', day: 'numeric', month: 'long', year: 'numeric' })}</span></div>
        ${admin() ? `<div class="avatar">${avatarHTML()}</div>` : `<button class="top-user" data-page="profil" aria-label="Profil saya"><div class="avatar">${avatarHTML()}</div></button>`}</div></header>
      <section class="content" id="content"></section></main></div>`;
}

function skeleton() {
  const bar = (h, w = '100%') => `<div class="skel" style="height:${h}px;width:${w}"></div>`;
  return state.page === 'dashboard'
    ? `${bar(190)}<div class="stats" style="margin-top:22px">${[1, 2, 3, 4].map(() => bar(96)).join('')}</div>${bar(260)}`
    : `<div style="display:grid;gap:14px">${bar(44, '60%')}${bar(54)}${bar(54)}${bar(54)}${bar(54)}</div>`;
}

function setChrome() {
  $('#page-title').textContent = titles()[state.page] || 'PetCare';
  $('#page-sub').textContent = subtitles()[state.page] || '';
  $$('.nav button').forEach((b) => b.classList.toggle('active', b.dataset.page === state.page));
  document.title = `${titles()[state.page] || 'PetCare'} — PetCare`;
}

async function loadPage() {
  if (!$('#layout')) { $('#app').innerHTML = shell(); icons(); }
  setChrome();
  const c = $('#content');
  const seq = ++loadSeq;
  c.classList.remove('enter');
  c.innerHTML = skeleton();
  try {
    const fn = { dashboard: pageDashboard, pelanggan: pagePelanggan, hewan: pageHewan, jenis: pageJenis, layanan: pageLayanan, booking: pageBooking, riwayat: pageRiwayat, profil: pageProfil }[state.page] || pageDashboard;
    const html = await fn();
    if (seq !== loadSeq) return;
    c.innerHTML = html;
    c.classList.add('enter');
    enhance(c);
    icons();
  } catch (e) {
    if (seq !== loadSeq) return;
    c.innerHTML = `<div class="panel"><div class="empty">${i3('cat_face', 80)}<p>${esc(e.message)}</p><button class="btn" id="retry">${icon('refresh-cw')} Coba lagi</button></div></div>`;
    $('#retry').onclick = loadPage;
    icons();
  }
}

function goto(page) {
  state.page = page;
  closeDrawer();
  window.scrollTo({ top: 0, behavior: reduceMotion() ? 'auto' : 'smooth' });
  loadPage();
}
function closeDrawer() { $('#sidebar')?.classList.remove('open'); $('#sidebar-overlay')?.classList.remove('show'); }
function toggleSidebar() {
  const sb = $('#sidebar');
  if (isMobile()) { const open = sb.classList.toggle('open'); $('#sidebar-overlay').classList.toggle('show', open); }
  else { state.collapsed = !state.collapsed; localStorage.setItem('petcare_sb', state.collapsed ? '1' : '0'); $('#layout').classList.toggle('sidebar-collapsed', state.collapsed); }
}

/* ---------- Komponen ---------- */
function stat(label, value, ico3d, fmt = 'num') {
  const n = Number(value || 0);
  return `<div class="stat"><div class="stat-t"><span class="lbl">${label}</span><strong data-count="${n}" data-fmt="${fmt}">${fmt === 'money' ? money(n) : n}</strong></div>${i3(ico3d, 52)}</div>`;
}
function badge(s) {
  const c = s === 'Selesai' ? 'done' : s === 'Dikonfirmasi' ? 'confirm' : s === 'Menunggu Konfirmasi' ? 'pending' : s === 'Ditolak' ? 'reject' : 'cancel';
  return `<span class="badge ${c}">${esc(s)}</span>`;
}
function emptyState(msg, img = 'cat_face') { return `<div class="empty">${i3(img, 84, 'float')}<div>${msg}</div></div>`; }

// Tabel generik: pencarian, filter status otomatis, urut kolom, dan tampilan kartu di ponsel.
function table(headers, rows, empty = 'Belum ada data.', { toolbar = true, filter = true } = {}) {
  const has = !!rows;
  return `<div class="tbl">${toolbar ? `<div class="toolbar table-tools"><div class="search">${icon('search', 16)}<input data-table-search type="search" placeholder="Cari di tabel ini…" aria-label="Cari di tabel"><button class="clear" type="button" data-clear hidden aria-label="Hapus pencarian">${icon('x', 13)}</button></div>${filter ? '<select class="table-filter" data-table-filter aria-label="Filter status" hidden><option value="">Semua status</option></select>' : ''}</div>` : ''}
    <div class="panel"><div class="table-wrap"><table class="rt"><thead><tr>${headers.map((x) => `<th>${x}</th>`).join('')}</tr></thead><tbody>${has ? rows : `<tr class="row-empty"><td colspan="${headers.length}">${emptyState(empty)}</td></tr>`}</tbody></table></div>
    <div class="table-foot"><span data-table-count>${has ? (rows.match(/<tr[ >]/g) || []).length : 0} data</span></div></div>
    <div class="empty no-result">${i3('hedgehog', 64)}<div>Tidak ada data yang cocok.</div></div></div>`;
}

const sortKey = (t) => {
  t = t.trim();
  const m = t.match(/^(\d{1,2}) (\w{3,4})\.? (\d{4})$/);
  if (m) { const mo = ['jan', 'feb', 'mar', 'apr', 'mei', 'jun', 'jul', 'agu', 'sep', 'okt', 'nov', 'des'].indexOf(m[2].toLowerCase().slice(0, 3)); if (mo >= 0) return Date.UTC(+m[3], mo, +m[1]); }
  if (/^Rp/.test(t) || /^#?\d+([.,]\d+)?( kg| menit)?$/.test(t)) { const n = parseFloat(t.replace(/[^\d,-]/g, '').replace(',', '.')); if (!isNaN(n)) return n; }
  return t.toLowerCase();
};

function enhanceTable(tbl) {
  const ths = $$('thead th', tbl);
  $$('tbody tr:not(.row-empty)', tbl).forEach((tr) => [...tr.children].forEach((td, i) => {
    const h = ths[i]?.textContent.trim() || '';
    if (h === 'Aksi') td.classList.add('cell-actions'); else td.dataset.label = h;
  }));
  ths.forEach((th, i) => {
    if (th.textContent.trim() === 'Aksi') return;
    th.classList.add('sortable');
    th.onclick = () => {
      const dir = th.classList.contains('asc') ? 'desc' : 'asc';
      ths.forEach((x) => x.classList.remove('asc', 'desc'));
      th.classList.add(dir);
      const body = $('tbody', tbl);
      const rows = $$('tr:not(.row-empty)', body);
      rows.sort((a, b) => {
        const x = sortKey(a.children[i]?.innerText || ''), y = sortKey(b.children[i]?.innerText || '');
        const r = typeof x === 'number' && typeof y === 'number' ? x - y : String(x).localeCompare(String(y), 'id', { numeric: true });
        return dir === 'asc' ? r : -r;
      });
      rows.forEach((r) => body.append(r));
    };
  });
  const sel = $('[data-table-filter]', tbl);
  if (sel) {
    const set = new Set($$('tbody .badge', tbl).map((b) => b.textContent.trim()));
    if (set.size > 1) { sel.insertAdjacentHTML('beforeend', [...set].sort().map((s) => `<option>${esc(s)}</option>`).join('')); sel.hidden = false; }
  }
}

function applyTableFilter(tbl) {
  const q = ($('[data-table-search]', tbl)?.value || '').toLowerCase().trim();
  const st = $('[data-table-filter]', tbl)?.value || '';
  $('[data-clear]', tbl)?.toggleAttribute('hidden', !q);
  let shown = 0, total = 0;
  $$('tbody tr:not(.row-empty)', tbl).forEach((r) => {
    total++;
    const okQ = !q || r.innerText.toLowerCase().includes(q);
    const okS = !st || $$('.badge', r).some((b) => b.textContent.trim() === st);
    r.hidden = !(okQ && okS);
    if (!r.hidden) shown++;
  });
  const c = $('[data-table-count]', tbl);
  if (c) c.textContent = `${shown} data ditampilkan`;
  $('.no-result', tbl)?.classList.toggle('show', total > 0 && shown === 0);
}

function countUp(el) {
  const target = Number(el.dataset.count || 0);
  const fmt = (v) => (el.dataset.fmt === 'money' ? money(v) : Math.round(v).toLocaleString('id-ID'));
  if (reduceMotion() || !target) { el.textContent = fmt(target); return; }
  const t0 = performance.now(), dur = 800;
  const step = (t) => { const p = Math.min(1, (t - t0) / dur); el.textContent = fmt(target * (1 - Math.pow(1 - p, 3))); if (p < 1) requestAnimationFrame(step); };
  requestAnimationFrame(step);
}

function enhance(root) {
  $$('.tbl', root).forEach(enhanceTable);
  $$('[data-count]', root).forEach(countUp);
}

const greet = () => { const h = new Date().getHours(); return h < 11 ? 'Selamat pagi' : h < 15 ? 'Selamat siang' : h < 18 ? 'Selamat sore' : 'Selamat malam'; };
const firstName = () => (state.user?.nama || 'Pelanggan').split(' ')[0];

/* ---------- Halaman ---------- */
async function pageDashboard() {
  const [dr, pr] = await Promise.all([api('/dashboard'), api('/hewan?limit=6').catch(() => ({ data: [] }))]);
  const d = dr.data || {}, pets = pr.data || [], A = admin();
  const stats = A
    ? [stat('Total pelanggan', d.jumlah_pelanggan, 'red_heart'), stat('Hewan terdaftar', d.jumlah_hewan, 'paw_prints'), stat('Booking menunggu', d.booking_menunggu, 'hourglass_not_done'), stat('Total pendapatan', d.total_pendapatan, 'money_bag', 'money')]
    : [stat('Hewan saya', d.jumlah_hewan, 'paw_prints'), stat('Total booking', d.jumlah_booking, 'tear-off_calendar'), stat('Booking menunggu', d.booking_menunggu, 'hourglass_not_done'), stat('Riwayat perawatan', d.jumlah_riwayat, 'clipboard')];
  const waiting = Number(d.booking_menunggu || 0);
  const lead = A
    ? (waiting ? `Ada ${waiting} booking menunggu konfirmasi Anda.` : 'Semua booking sudah ditangani. Kerja bagus!')
    : (waiting ? `${waiting} booking Anda sedang menunggu konfirmasi.` : 'Pantau booking dan perawatan hewan kesayangan Anda.');
  const rows = (d.booking_terbaru || []).map((b) => `<tr><td><b>#${b.id}</b></td><td>${esc(b.pelanggan?.nama || 'Saya')}</td><td><div class="cell-pet">${petImg(b.hewan?.jenis?.nama_jenis)}<b>${esc(b.hewan?.nama_hewan || '-')}</b></div></td><td>${esc(b.layanan?.nama || '-')}</td><td>${date(b.tanggal)}</td><td>${badge(b.status)}</td></tr>`).join('');
  const petList = pets.length
    ? pets.map((p) => `<button class="mini-pet" data-action="detail-pet" data-id="${p.id}"><span class="mini-av" style="background:${spec(p.jenis?.nama_jenis).t}">${petImg(p.jenis?.nama_jenis, 34)}</span><span><b>${esc(p.nama_hewan)}</b><small>${esc(p.jenis?.nama_jenis || '')}${p.ras ? ' · ' + esc(p.ras) : ''}</small></span>${icon('chevron-right', 16)}</button>`).join('')
    : `<div class="empty">${i3('paw_prints', 64, 'float')}<div>Belum ada hewan terdaftar.</div>${A ? '' : `<button class="btn small" data-action="add-pet">${icon('plus')} Tambah hewan</button>`}</div>`;
  return `<section class="banner"><div class="banner-text"><small>${icon('sparkles', 14)} ${A ? 'Ringkasan petshop' : 'Beranda pelanggan'}</small>
      <h2>${greet()}, ${esc(A ? 'Admin' : firstName())}!</h2><p>${lead}</p>
      ${A ? `<button class="btn" data-action="walkin">${icon('plus')} Catat walk-in</button>` : `<button class="btn" data-action="new-booking">${icon('calendar-plus')} Ajukan booking</button>`}</div>
    <div class="banner-pets" aria-hidden="true"><div class="p">${i3('dog_face', 118, 'float')}</div><div class="p">${i3('cat_face', 138, 'float d1')}</div><div class="p">${i3('rabbit_face', 110, 'float d2')}</div></div></section>
    <div class="stats">${stats.join('')}</div>
    <div class="dash-grid"><div class="panel"><div class="panel-head"><h3>Aktivitas booking terbaru</h3><button class="btn light small" data-page="booking">Lihat semua ${icon('arrow-right', 14)}</button></div>
      ${table(['ID', 'Pelanggan', 'Hewan', 'Layanan', 'Tanggal', 'Status'], rows, 'Belum ada booking.', { toolbar: false }).replace('<div class="panel">', '<div class="panel flat">')}</div>
      <div class="panel"><div class="panel-head"><h3>${A ? 'Hewan terdaftar' : 'Hewan kesayangan'}</h3><button class="btn light small" data-page="hewan">Semua ${icon('arrow-right', 14)}</button></div><div class="mini-list">${petList}</div></div></div>`;
}

async function pagePelanggan() {
  const d = (await api('/pelanggan?limit=100')).data || [];
  return `<div class="welcome"><div><h2>Data Pelanggan</h2><p>Kelola data pemilik hewan. Data hewan dikelola pada menu Data Hewan.</p></div><button class="btn" data-action="add-customer">${icon('user-plus')} Tambah pelanggan</button></div>
    ${table(['Nama', 'Email', 'Telepon', 'Alamat'], d.map((x) => `<tr><td><div class="cell-pet"><span class="avatar sm">${esc((x.nama || '?').charAt(0).toUpperCase())}</span><b>${esc(x.nama)}</b></div></td><td>${esc(x.email)}</td><td>${esc(x.telepon || '-')}</td><td>${esc(x.alamat || '-')}</td></tr>`).join(''), 'Belum ada pelanggan.')}`;
}

const kelaminLabel = (k) => (k === 'Betina' ? '♀ Betina' : '♂ Jantan');
function petCard(x) {
  const jn = x.jenis?.nama_jenis, s = spec(jn), A = admin();
  const chips = [x.berat_kg ? `${x.berat_kg} kg` : '', x.umur || '', x.warna || ''].filter(Boolean).map((c) => `<span class="chip">${esc(c)}</span>`).join('');
  return `<article class="pet-card" tabindex="0" role="button" aria-label="Lihat detail ${esc(x.nama_hewan)}" data-action="detail-pet" data-id="${x.id}" data-q="${esc([x.nama_hewan, jn, x.ras, x.warna, x.pemilik?.nama].join(' ').toLowerCase())}" data-jenis="${x.id_jenis}">
    <div class="pet-top" style="--tint:${s.t}"><span class="pet-gender">${kelaminLabel(x.jenis_kelamin)}</span>${i3(s.f, 96)}</div>
    <div class="pet-body"><div class="pet-name">${esc(x.nama_hewan)}</div><div class="pet-sub">${esc(jn || '-')}${x.ras ? ' · ' + esc(x.ras) : ''}</div>
      <div class="chips">${chips || '<span class="chip">Belum ada detail</span>'}</div>
      <div class="pet-foot">${A ? `<span class="owner">${icon('user-round')}<span>${esc(x.pemilik?.nama || '-')}</span></span>` : '<span></span>'}
        <div class="actions"><button class="icon-btn" title="Ubah" aria-label="Ubah ${esc(x.nama_hewan)}" data-action="edit-pet" data-id="${x.id}">${icon('pencil', 15)}</button><button class="icon-btn del" title="Hapus" aria-label="Hapus ${esc(x.nama_hewan)}" data-action="delete-pet" data-id="${x.id}">${icon('trash-2', 15)}</button></div></div></div></article>`;
}

async function pageHewan() {
  const [d, j] = await Promise.all([api('/hewan?limit=100'), api('/jenis-hewan?limit=100')]);
  const types = j.data || [], list = d.data || [], A = admin();
  state.cache.jenis = types; state.cache.hewan = list;
  const rows = list.map((x) => `<tr data-q="${esc([x.nama_hewan, x.jenis?.nama_jenis, x.ras, x.warna, x.pemilik?.nama].join(' ').toLowerCase())}" data-jenis="${x.id_jenis}"><td><div class="cell-pet">${petImg(x.jenis?.nama_jenis)}<b>${esc(x.nama_hewan)}</b></div></td>${A ? `<td>${esc(x.pemilik?.nama || '-')}</td>` : ''}<td>${esc(x.jenis?.nama_jenis || '-')}</td><td>${esc(x.ras || '-')}</td><td>${esc(x.jenis_kelamin || '-')}</td><td>${x.berat_kg ? esc(x.berat_kg) + ' kg' : '-'}</td><td><div class="actions"><button class="icon-btn" title="Detail" aria-label="Detail" data-action="detail-pet" data-id="${x.id}">${icon('eye', 15)}</button><button class="icon-btn" title="Ubah" aria-label="Ubah" data-action="edit-pet" data-id="${x.id}">${icon('pencil', 15)}</button><button class="icon-btn del" title="Hapus" aria-label="Hapus" data-action="delete-pet" data-id="${x.id}">${icon('trash-2', 15)}</button></div></td></tr>`).join('');
  const body = list.length
    ? `<div class="pet-grid">${list.map(petCard).join('')}</div>${table(['Nama Hewan', ...(A ? ['Pelanggan'] : []), 'Jenis', 'Ras', 'Kelamin', 'Berat', 'Aksi'], rows, '', { toolbar: false })}<div class="empty no-result">${i3('hedgehog', 64)}<div>Tidak ada hewan yang cocok dengan pencarian.</div></div>`
    : `<div class="panel"><div class="empty">${i3('paw_prints', 90, 'float')}<div>Belum ada hewan terdaftar.</div><button class="btn" data-action="add-pet">${icon('plus')} Tambah hewan pertama</button></div></div>`;
  return `<div class="welcome"><div><h2>${A ? 'Seluruh Data Hewan' : 'Hewan Saya'}</h2><p>${A ? 'Data hewan dari seluruh pelanggan.' : 'Daftar hewan peliharaan yang Anda daftarkan.'} ${list.length ? `<b>${list.length}</b> hewan.` : ''}</p></div><button class="btn" data-action="add-pet">${icon('plus')} Tambah hewan</button></div>
    ${list.length ? `<div class="toolbar"><div class="search">${icon('search', 16)}<input id="pet-q" type="search" placeholder="Cari nama, ras, atau pemilik…" aria-label="Cari hewan"><button class="clear" type="button" data-clear-pet hidden aria-label="Hapus pencarian">${icon('x', 13)}</button></div>
      <select class="table-filter" id="pet-jenis" aria-label="Filter jenis"><option value="">Semua jenis</option>${types.map((t) => `<option value="${t.id}">${esc(t.nama_jenis)}</option>`).join('')}</select>
      <div class="seg" role="group" aria-label="Tampilan"><button data-view="cards" class="${state.petView === 'cards' ? 'on' : ''}">${icon('layout-grid')} Kartu</button><button data-view="table" class="${state.petView === 'table' ? 'on' : ''}">${icon('table-2')} Tabel</button></div></div>` : ''}
    <div id="pet-view" class="view-${state.petView}">${body}</div>`;
}

function applyPetFilter() {
  const q = ($('#pet-q')?.value || '').toLowerCase().trim(), j = $('#pet-jenis')?.value || '';
  $('[data-clear-pet]')?.toggleAttribute('hidden', !q);
  let shown = 0, total = 0;
  $$('#pet-view .pet-card, #pet-view tbody tr[data-q]').forEach((el) => {
    const ok = (!q || el.dataset.q.includes(q)) && (!j || el.dataset.jenis === j);
    el.hidden = !ok;
    if (el.classList.contains('pet-card')) { total++; if (ok) shown++; }
  });
  $('#pet-view > .no-result')?.classList.toggle('show', total > 0 && shown === 0);
}

async function pageJenis() {
  const d = (await api('/jenis-hewan?limit=100')).data || [];
  state.cache.jenis = d;
  const A = admin();
  const aksi = (x) => `<td><div class="actions"><button class="icon-btn" title="Detail" aria-label="Detail ${esc(x.nama_jenis)}" data-action="detail-type" data-id="${x.id}">${icon('eye', 15)}</button><button class="icon-btn" title="Ubah" aria-label="Ubah ${esc(x.nama_jenis)}" data-action="edit-type" data-id="${x.id}">${icon('pencil', 15)}</button><button class="icon-btn del" title="Hapus" aria-label="Hapus ${esc(x.nama_jenis)}" data-action="delete-type" data-id="${x.id}">${icon('trash-2', 15)}</button></div></td>`;
  return `<div class="welcome"><div><h2>Jenis Hewan</h2><p>Kategori hewan yang dapat didaftarkan pelanggan.</p></div>${A ? `<button class="btn" data-action="add-type">${icon('plus')} Tambah jenis</button>` : ''}</div>
    ${table(['Nama Jenis', 'Deskripsi', 'Jumlah Hewan', ...(A ? ['Aksi'] : [])], d.map((x) => `<tr><td><div class="cell-pet">${petImg(x.nama_jenis)}<b>${esc(x.nama_jenis)}</b></div></td><td>${esc(x.deskripsi || '-')}</td><td>${Number(x.jumlah_hewan || 0)}</td>${A ? aksi(x) : ''}</tr>`).join(''), 'Belum ada jenis hewan.', { filter: false })}`;
}

async function pageLayanan() {
  const d = (await api('/layanan?limit=100')).data || [];
  state.cache.layanan = d;
  const head = `<div class="welcome"><div><h2>${admin() ? 'Kelola Layanan' : 'Layanan PetCare'}</h2><p>${admin() ? 'Atur jenis layanan, harga, dan status ketersediaan.' : 'Pilih layanan yang tersedia untuk hewan Anda.'}</p></div>${admin() ? `<button class="btn" data-action="add-service">${icon('plus')} Tambah layanan</button>` : ''}</div>`;
  if (!admin()) {
    const act = d.filter((x) => x.aktif !== false);
    if (!act.length) return head + `<div class="panel">${emptyState('Belum ada layanan tersedia.')}</div>`;
    return head + `<div class="toolbar"><div class="search">${icon('search', 16)}<input id="svc-q" type="search" placeholder="Cari layanan…" aria-label="Cari layanan"><button class="clear" type="button" data-clear-svc hidden aria-label="Hapus pencarian">${icon('x', 13)}</button></div><span class="muted" id="svc-count">${act.length} layanan</span></div>
      <div class="svc-grid">${act.map((x) => `<article class="svc-card" data-q="${esc([x.nama, x.deskripsi, x.harga, x.durasi_menit + ' menit'].join(' ').toLowerCase())}">${i3(svc(x.nama).f, 62)}<h3>${esc(x.nama)}</h3><p>${esc(x.deskripsi || 'Perawatan terbaik untuk hewan kesayangan Anda.')}</p><div class="svc-meta"><div><div class="svc-price">${money(x.harga)}</div><small class="muted">${x.durasi_menit} menit</small></div><button class="btn small" data-action="new-booking" data-svc="${x.id}">${icon('calendar-plus', 14)} Booking</button></div></article>`).join('')}</div>
      <div class="empty no-result" id="svc-none">${i3('hedgehog', 64)}<div>Tidak ada layanan yang cocok dengan pencarian.</div></div>`;
  }
  return head + table(['Nama Layanan', 'Deskripsi', 'Durasi', 'Harga', 'Status', 'Aksi'], d.map((x) => `<tr><td><div class="cell-pet">${i3(svc(x.nama).f, 32)}<b>${esc(x.nama)}</b></div></td><td>${esc(x.deskripsi || '-')}</td><td>${x.durasi_menit} menit</td><td>${money(x.harga)}</td><td>${x.aktif ? '<span class="badge done">Aktif</span>' : '<span class="badge cancel">Nonaktif</span>'}</td><td><div class="actions"><button class="icon-btn" title="Detail" aria-label="Detail" data-action="detail-service" data-id="${x.id}">${icon('eye', 14)}</button><button class="icon-btn" title="Ubah" aria-label="Ubah" data-action="edit-service" data-id="${x.id}">${icon('pencil', 14)}</button><button class="icon-btn del" title="Hapus" aria-label="Hapus" data-action="delete-service" data-id="${x.id}">${icon('trash-2', 14)}</button></div></td></tr>`).join(''), 'Belum ada layanan.');
}

const STATUS_BOOKING = ['Menunggu Konfirmasi', 'Dikonfirmasi', 'Selesai', 'Ditolak', 'Dibatalkan'];
const qstring = (o) => Object.entries(o).filter(([, v]) => v).map(([k, v]) => `${k}=${encodeURIComponent(v)}`).join('&');
const filterActive = (kind) => Object.values(state.filters[kind]).some(Boolean);

// Bilah filter: status (khusus booking) dan rentang tanggal. Nilai disimpan di state.filters.
function filterBar(kind, title) {
  const f = state.filters[kind];
  return `<div class="fbar" data-kind="${kind}">
    ${kind === 'booking' ? `<div class="fchips" role="group" aria-label="Filter status">${['', ...STATUS_BOOKING].map((s) => `<button type="button" class="fchip ${f.status === s ? 'on' : ''}" data-filter-status="${esc(s)}">${s || 'Semua'}</button>`).join('')}</div>` : `<div class="fbar-title">${icon('calendar-range', 16)} ${title}</div>`}
    <div class="fdates"><label>${icon('calendar-days', 15)}<span>Dari</span><input type="date" data-filter-date="dari" value="${esc(f.dari)}" ${f.sampai ? `max="${esc(f.sampai)}"` : ''} aria-label="${title}, dari tanggal"></label>
      <label>${icon('calendar-days', 15)}<span>Sampai</span><input type="date" data-filter-date="sampai" value="${esc(f.sampai)}" ${f.dari ? `min="${esc(f.dari)}"` : ''} aria-label="${title}, sampai tanggal"></label>
      <button type="button" class="btn light small" data-filter-reset ${filterActive(kind) ? '' : 'hidden'}>${icon('rotate-ccw', 14)} Reset</button></div></div>`;
}
function syncFilterBar(kind) {
  const f = state.filters[kind], bar = $(`.fbar[data-kind="${kind}"]`);
  if (!bar) return;
  $$('[data-filter-status]', bar).forEach((b) => b.classList.toggle('on', b.dataset.filterStatus === (f.status || '')));
  const a = $('[data-filter-date="dari"]', bar), z = $('[data-filter-date="sampai"]', bar);
  if (a) { a.value = f.dari; if (f.sampai) a.max = f.sampai; else a.removeAttribute('max'); }
  if (z) { z.value = f.sampai; if (f.dari) z.min = f.dari; else z.removeAttribute('min'); }
  $('[data-filter-reset]', bar)?.toggleAttribute('hidden', !filterActive(kind));
}
// Muat ulang hanya daftar hasil (tanpa mengganti seluruh halaman) saat filter berubah.
async function refreshResults(kind) {
  const box = $('#results');
  if (!box) return;
  const seq = ++loadSeq;
  box.classList.add('busy');
  try {
    const html = await (kind === 'booking' ? bookingResults() : riwayatResults());
    if (seq !== loadSeq) return;
    box.innerHTML = html;
    enhance(box);
    icons();
  } catch (x) { toast(x.message, true); }
  if (seq === loadSeq) box.classList.remove('busy');
}

async function bookingResults() {
  const qs = qstring(state.filters.booking);
  const d = (await api('/booking?limit=100' + (qs ? '&' + qs : ''))).data || [];
  state.cache.booking = d;
  const A = admin();
  const btn = (ic, title, status, id, cls = '') => `<button class="icon-btn ${cls}" title="${title}" aria-label="${title}" data-action="booking-status" data-status="${status}" data-id="${id}">${icon(ic, 15)}</button>`;
  const rows = d.map((x) => `<tr><td>#${x.id}</td><td>${esc(x.pelanggan?.nama || 'Saya')}</td><td><div class="cell-pet">${petImg(x.hewan?.jenis?.nama_jenis)}<b>${esc(x.hewan?.nama_hewan || '-')}</b></div></td><td>${esc(x.layanan?.nama || '-')}</td><td>${date(x.tanggal)}</td><td>${esc(x.waktu)}</td><td>${money(x.harga_saat_booking)}</td><td>${badge(x.status)}${x.catatan_penolakan ? `<small class="reject-note">${esc(x.catatan_penolakan)}</small>` : ''}</td><td><div class="actions"><button class="icon-btn" title="Detail" aria-label="Detail booking" data-action="detail-booking" data-id="${x.id}">${icon('eye', 15)}</button>${A && x.status === 'Menunggu Konfirmasi' ? btn('check', 'Konfirmasi', 'Dikonfirmasi', x.id) + btn('x', 'Tolak dan kirim catatan', 'Ditolak', x.id, 'del') : ''}${!A && ['Menunggu Konfirmasi', 'Dikonfirmasi'].includes(x.status) ? btn('ban', 'Batalkan', 'Dibatalkan', x.id, 'del') : ''}${A && x.status === 'Dikonfirmasi' ? `<button class="icon-btn" title="Catat selesai" aria-label="Catat selesai" data-action="finish-booking" data-id="${x.id}">${icon('clipboard-check', 15)}</button>` : ''}</div></td></tr>`).join('');
  return table(['ID', 'Pelanggan', 'Hewan', 'Layanan', 'Tanggal', 'Jam', 'Harga', 'Status', 'Aksi'], rows, filterActive('booking') ? 'Tidak ada booking yang cocok dengan filter.' : 'Belum ada booking.', { filter: false });
}

async function pageBooking() {
  const results = await bookingResults();
  return `<div class="welcome"><div><h2>${admin() ? 'Permintaan Booking' : 'Booking Saya'}</h2><p>${admin() ? 'Konfirmasi permintaan pelanggan. Jika jadwal bertabrakan, tolak dan kirim catatan.' : 'Ajukan jadwal perawatan dan pantau status konfirmasi.'}</p></div>${admin() ? `<button class="btn" data-action="walkin">${icon('plus')} Catat walk-in</button>` : `<button class="btn" data-action="new-booking">${icon('calendar-plus')} Ajukan booking</button>`}</div>
    ${filterBar('booking', 'Tanggal booking')}
    <div id="results">${results}</div>`;
}

async function riwayatResults() {
  const qs = qstring(state.filters.riwayat);
  const d = (await api('/riwayat?limit=100' + (qs ? '&' + qs : ''))).data || [];
  const total = d.reduce((s, x) => s + Number(x.biaya || 0), 0);
  const rows = d.map((x) => `<tr><td>${date(x.tanggal_perawatan)}</td><td><div class="cell-pet">${petImg(x.hewan?.jenis?.nama_jenis)}<b>${esc(x.hewan?.nama_hewan || '-')}</b></div></td><td>${esc(x.jenis_perawatan || '-')}</td><td>${esc(x.nama_petugas || '-')}</td><td>${esc(x.hasil_pemeriksaan || x.catatan || '-')}</td><td>${money(x.biaya)}</td></tr>`).join('');
  return `${d.length ? `<div class="summary">${i3('money_bag', 34)}<div><small>${filterActive('riwayat') ? 'Total biaya (sesuai filter)' : 'Total biaya perawatan'}</small><b>${money(total)}</b></div><div><small>Jumlah perawatan</small><b>${d.length}</b></div></div>` : ''}
    ${table(['Tanggal', 'Hewan', 'Jenis Perawatan', 'Petugas', 'Hasil', 'Biaya'], rows, filterActive('riwayat') ? 'Tidak ada riwayat pada rentang tanggal tersebut.' : 'Belum ada riwayat perawatan.', { filter: false })}`;
}

async function pageRiwayat() {
  const results = await riwayatResults();
  return `<div class="welcome"><div><h2>Riwayat Perawatan</h2><p>${admin() ? 'Catatan hasil layanan yang sudah dilakukan.' : 'Lihat riwayat perawatan hewan Anda.'}</p></div>${admin() ? `<button class="btn" data-action="walkin">${icon('plus')} Catat walk-in</button>` : ''}</div>
    ${filterBar('riwayat', 'Tanggal perawatan')}
    <div id="results">${results}</div>`;
}

async function pageProfil() {
  const u = state.user || {};
  return `<div class="welcome"><div><h2>Profil Saya</h2><p>Kelola informasi akun dan foto profil Anda.</p></div></div>
    <div class="profile-layout"><div class="panel profile-photo-card"><div class="profile-cover"></div><div class="profile-avatar-wrap"><div class="profile-avatar">${u.foto_profil ? `<img src="/uploads/${encodeURIComponent(u.foto_profil)}" alt="Foto profil">` : i3('cat_face', 70)}</div></div>
      <h3>${esc(u.nama || 'Pelanggan')}</h3><p>${esc(u.email || '')}</p>
      <label class="btn light upload-label">${icon('camera')} Ganti foto<input type="file" id="profile-photo" accept="image/png,image/jpeg" hidden></label><small>JPG/PNG, maksimal 2 MB</small>
      <div class="profile-meta"><span>${icon('shield-check')} Akun ${esc(u.role || 'pelanggan')}</span><span>${icon('calendar-check')} Anggota PetCare</span></div></div>
      <div class="panel profile-card"><div class="panel-head"><h3>Informasi Profil</h3>${icon('user-round')}</div><div class="panel-body"><form id="profile-form">
        <div class="field"><label>Nama lengkap</label><input name="nama" required value="${esc(u.nama)}"></div>
        <div class="field"><label>Email</label><input disabled value="${esc(u.email)}"></div>
        <div class="field"><label>Nomor telepon</label><input name="telepon" value="${esc(u.telepon || '')}"></div>
        <div class="field"><label>Alamat</label><textarea name="alamat">${esc(u.alamat || '')}</textarea></div>
        <button class="btn">${icon('save')} Simpan perubahan</button></form></div></div></div>`;
}

/* ---------- Landing & autentikasi ---------- */
function probe(url, ok) { const im = new Image(); im.onload = () => ok(); im.src = url; }

function landingView() {
  document.title = 'PetCare — Perawatan penuh kasih untuk sahabat berbulu';
  $('#app').innerHTML = `<div class="landing"><header class="landing-bar" id="landing-bar"><nav class="landing-nav" aria-label="Navigasi utama">
      <div class="brand"><div class="brand-mark">${i3('paw_prints', 28)}</div><div>PetCare<small>ANIMAL CARE SYSTEM</small></div></div>
      <div class="landing-links" id="landing-links"><a href="#fitur">Fitur</a><a href="#layanan">Layanan</a><button class="btn outline" id="landing-login">Masuk</button><button class="btn" id="landing-register">Daftar</button></div>
      <button class="landing-toggle" id="landing-toggle" aria-label="Buka menu">${icon('menu')}</button></nav></header>
    <section class="hero"><div class="hero-copy"><span class="eyebrow">${icon('heart-pulse', 15)} Perawatan yang terasa seperti di rumah</span>
        <h1>Perawatan penuh kasih untuk <em>sahabat terbaikmu.</em></h1>
        <p>Booking layanan klinik, kelola data hewan, dan pantau riwayat perawatan dalam satu tempat yang mudah digunakan.</p>
        <div class="hero-actions"><button class="btn" id="hero-register">Mulai sekarang ${icon('arrow-right')}</button><button class="btn light" id="hero-login">Saya sudah punya akun</button></div>
        <div class="hero-proof"><span>${icon('shield-check')} Data tersimpan aman</span><span>${icon('calendar-check')} Booking praktis</span><span>${icon('heart-pulse')} Riwayat lengkap</span></div></div>
      <div class="hero-visual" id="hero-visual"><div class="hero-orbit"></div><div class="hero-orbit orbit-two"></div>
        <div class="hero-stage" id="hero-stage"><div class="photo"></div><div class="pets"><div class="p p1">${i3('dog_face', 184, 'float')}</div><div class="p p2">${i3('cat_face', 112, 'float d1')}</div><div class="p p3">${i3('rabbit_face', 104, 'float d2')}</div></div></div>
        <div class="floating-note note-top">${i3('stethoscope', 38)}<span><b>Perawatan lengkap</b><small>Untuk sahabat berbulu</small></span></div>
        <div class="floating-note note-bottom">${i3('tear-off_calendar', 38)}<span><b>Booking mudah</b><small>Jadwal lebih teratur</small></span></div></div></section>
    <section class="feature-section" id="fitur"><div class="section-heading"><span class="eyebrow">${icon('sparkles', 14)} Kenapa PetCare?</span><h2>Semua kebutuhan hewan, lebih terorganisir</h2><p>Satu aplikasi untuk pemilik hewan dan tim klinik.</p></div>
      <div class="feature-grid"><article class="feature-card">${i3('tear-off_calendar', 64)}<h3>Booking praktis</h3><p>Ajukan jadwal layanan lalu tunggu konfirmasi dari admin, tanpa antre.</p></article>
        <article class="feature-card">${i3('paw_prints', 64)}<h3>Data hewan lengkap</h3><p>Simpan jenis, ras, berat, dan catatan khusus setiap hewan dalam satu profil.</p></article>
        <article class="feature-card">${i3('clipboard', 64)}<h3>Riwayat perawatan</h3><p>Pantau perawatan yang sudah dilakukan beserta biayanya kapan saja.</p></article></div></section>
    <section class="services" id="layanan"><div class="section-heading"><span class="eyebrow">${icon('stethoscope', 14)} Layanan</span><h2>Perawatan yang paling sering dicari</h2></div>
      <div class="svc-row">${[['bathtub', 'Mandi & grooming', 'Bersih, wangi, nyaman', '#dcefff'], ['syringe', 'Vaksinasi', 'Lindungi dari penyakit', '#ffe3ee'], ['stethoscope', 'Pemeriksaan', 'Cek kesehatan rutin', '#dff5ee'], ['scissors', 'Potong kuku', 'Rapi dan aman', '#fdf0c9']].map(([f, t, s, c]) => `<div class="svc-tile" style="--tint:${c}">${i3(f, 72)}<b>${t}</b><small>${s}</small></div>`).join('')}</div></section>
    <section class="cta-strip"><div class="cta-box"><div><h2>Siap merawat si kecil dengan lebih baik?</h2><p>Buat akun gratis dan daftarkan hewan kesayangan Anda dalam hitungan menit.</p><button class="btn" id="cta-register">Daftar sekarang ${icon('arrow-right')}</button></div>
      <div class="cta-pets" aria-hidden="true">${i3('hamster', 100, 'float')}${i3('cat_face', 130, 'float d1')}${i3('parrot', 100, 'float d2')}</div></div></section>
    <footer class="landing-footer">© ${new Date().getFullYear()} PetCare Animal Care System</footer></div>`;
  icons();
  $('#landing-login').onclick = $('#hero-login').onclick = () => authView(false);
  $('#landing-register').onclick = $('#hero-register').onclick = $('#cta-register').onclick = () => authView(true);
  $('#landing-toggle').onclick = () => $('#landing-links').classList.toggle('show');
  $$('#landing-links a').forEach((a) => (a.onclick = () => $('#landing-links').classList.remove('show')));
  const bar = $('#landing-bar');
  const onScroll = () => { if (!bar.isConnected) return window.removeEventListener('scroll', onScroll); bar.classList.toggle('scrolled', window.scrollY > 8); };
  window.addEventListener('scroll', onScroll, { passive: true });
  // Efek parallax ringan mengikuti kursor.
  const vis = $('#hero-visual');
  if (!reduceMotion() && window.matchMedia('(hover:hover)').matches) {
    vis.addEventListener('mousemove', (e) => { const r = vis.getBoundingClientRect(); vis.style.setProperty('--mx', ((e.clientX - r.left) / r.width - 0.5).toFixed(2)); vis.style.setProperty('--my', ((e.clientY - r.top) / r.height - 0.5).toFixed(2)); });
    vis.addEventListener('mouseleave', () => { vis.style.setProperty('--mx', 0); vis.style.setProperty('--my', 0); });
  }
  // Jika foto landing tersedia di /assets/landing-pet.jpg, tampilkan sebagai ganti ilustrasi.
  probe('/assets/landing-pet.jpg', () => { const st = $('#hero-stage'); if (!st) return; $('.photo', st).style.backgroundImage = 'url(/assets/landing-pet.jpg)'; st.classList.add('has-photo'); });
  window.scrollTo(0, 0);
}

function authView(register = false) {
  document.title = (register ? 'Daftar' : 'Masuk') + ' — PetCare';
  $('#app').innerHTML = `<div class="auth-screen"><section class="auth-art" id="auth-art"><div class="auth-photo"></div><button class="back-home" id="back-home">${icon('arrow-left')} Kembali ke beranda</button>
      <h1>Perawatan terbaik<br>untuk sahabat Anda.</h1><p>Kelola data hewan, ajukan booking layanan, dan pantau riwayat perawatan dalam satu tempat.</p>
      <div class="auth-scene" aria-hidden="true"><div class="p">${i3('cat_face', 140, 'float')}</div><div class="p">${i3('dog_face', 168, 'float d1')}</div><div class="p">${i3('rabbit_face', 136, 'float d2')}</div></div></section>
    <section class="auth-form"><div class="auth-form-inner"><div class="auth-brand"><div class="brand-mark">${i3('paw_prints', 28)}</div>PetCare</div>
      <h2>${register ? 'Buat akun pelanggan' : 'Selamat datang kembali'}</h2><p>${register ? 'Daftar untuk mulai menggunakan layanan PetCare.' : 'Masuk ke akun PetCare Anda.'}</p>
      <form id="auth-form">${register ? `<div class="field"><label for="a-nama">Nama lengkap</label><input id="a-nama" name="nama" autocomplete="name" required></div>` : ''}
        <div class="field"><label for="a-email">Email</label><input id="a-email" name="email" type="email" autocomplete="email" required></div>
        <div class="field"><label for="a-pw">Kata sandi</label><div class="pw"><input id="a-pw" name="password" type="password" minlength="8" autocomplete="${register ? 'new-password' : 'current-password'}" required><button type="button" id="pw-toggle" aria-label="Tampilkan kata sandi">${icon('eye')}</button></div></div>
        <button class="btn auth-submit" type="submit">${register ? 'Daftar' : 'Masuk'} ${icon('arrow-right')}</button></form>
      <p class="auth-switch">${register ? 'Sudah punya akun?' : 'Belum punya akun?'} <span class="link" id="switch-auth" role="button" tabindex="0">${register ? 'Masuk' : 'Daftar sekarang'}</span></p></div></section></div>`;
  icons();
  $('#back-home').onclick = landingView;
  $('#switch-auth').onclick = () => authView(!register);
  $('#pw-toggle').onclick = () => { const i = $('#a-pw'), show = i.type === 'password'; i.type = show ? 'text' : 'password'; $('#pw-toggle').innerHTML = icon(show ? 'eye-off' : 'eye'); icons(); };
  $('#auth-form').onsubmit = async (e) => {
    e.preventDefault();
    const btn = $('.auth-submit'), old = btn.innerHTML;
    btn.disabled = true; btn.textContent = 'Memproses…';
    const v = Object.fromEntries(new FormData(e.target));
    try {
      if (register) { await api('/auth/register', { method: 'POST', body: JSON.stringify(v) }); toast('Registrasi berhasil. Silakan masuk.'); authView(false); }
      else { const r = await api('/auth/login', { method: 'POST', body: JSON.stringify(v) }); toast('Selamat datang kembali!'); setSession(r.data); }
    } catch (x) { toast(x.message, true); btn.disabled = false; btn.innerHTML = old; icons(); }
  };
  probe('/assets/login-pet.jpg', () => { const a = $('#auth-art'); if (!a) return; $('.auth-photo', a).style.backgroundImage = 'url(/assets/login-pet.jpg)'; a.classList.add('has-photo'); });
  window.scrollTo(0, 0);
}

/* ---------- Form ---------- */
const field = (label, name, type = 'text', value = '', required = true, extra = '') => `<div class="field"><label>${label}</label><input name="${name}" type="${type}" value="${esc(value)}" ${required ? 'required' : ''} ${extra}></div>`;
const selectField = (label, name, options, sel = '') => `<div class="field"><label>${label}</label><select name="${name}" required>${options.map((o) => `<option value="${o.value}" ${String(o.value) === String(sel) ? 'selected' : ''}>${esc(o.label)}</option>`).join('')}</select></div>`;

async function addPet(customerId = null, existing = null) {
  const [j, p] = await Promise.all([api('/jenis-hewan?limit=100'), admin() ? api('/pelanggan?limit=100') : Promise.resolve({ data: [] })]);
  const types = j.data || [], customers = p.data || [];
  let body = '';
  if (admin()) body += `<div class="field"><label>Pelanggan</label><select name="user_id" required>${customers.map((x) => `<option value="${x.id}" ${customerId === x.id ? 'selected' : ''}>${esc(x.nama + ' — ' + x.email)}</option>`).join('')}</select></div>`;
  body += field('Nama hewan', 'nama_hewan', 'text', existing?.nama_hewan || '')
    + `<div class="field"><label>Jenis hewan</label><select name="id_jenis" required>${types.map((x) => `<option value="${x.id}" ${existing?.id_jenis === x.id ? 'selected' : ''}>${esc(x.nama_jenis)}</option>`).join('')}</select></div>`
    + field('Ras', 'ras', 'text', existing?.ras || '', false)
    + `<div class="field"><label>Jenis kelamin</label><select name="jenis_kelamin" required><option ${existing?.jenis_kelamin === 'Jantan' ? 'selected' : ''}>Jantan</option><option ${existing?.jenis_kelamin === 'Betina' ? 'selected' : ''}>Betina</option></select></div>`
    + field('Tanggal lahir', 'tanggal_lahir', 'date', existing?.tanggal_lahir ? String(existing.tanggal_lahir).slice(0, 10) : '', false, `max="${today()}"`)
    + field('Berat (kg)', 'berat_kg', 'number', existing?.berat_kg || '', false, 'step="0.01" min="0"')
    + field('Warna', 'warna', 'text', existing?.warna || '', false)
    + `<div class="field"><label>Catatan</label><textarea name="catatan" placeholder="Alergi, kebiasaan, kondisi khusus…">${esc(existing?.catatan || '')}</textarea></div>`;
  modal(existing ? 'Ubah Data Hewan' : 'Tambah Data Hewan', body, async (v) => {
    v.id_jenis = Number(v.id_jenis); v.berat_kg = v.berat_kg ? Number(v.berat_kg) : null;
    if (admin()) {
      if (existing) await api('/hewan/' + existing.id, { method: 'PUT', body: JSON.stringify(v) });
      else { v.user_id = Number(v.user_id); await api('/hewan/pelanggan', { method: 'POST', body: JSON.stringify(v) }); }
    } else await api('/hewan' + (existing ? '/' + existing.id : ''), { method: existing ? 'PUT' : 'POST', body: JSON.stringify(v) });
  }, 'Simpan', { success: existing ? 'Data hewan diperbarui.' : 'Hewan berhasil ditambahkan.' });
}

async function newBooking(svcId = '') {
  const [h, l] = await Promise.all([api('/hewan?limit=100'), api('/layanan?limit=100')]);
  const pets = h.data || [], services = (l.data || []).filter((x) => x.aktif !== false);
  if (!pets.length) { toast('Tambahkan hewan terlebih dahulu sebelum booking.', true); return goto('hewan'); }
  const body = selectField('Pilih hewan', 'id_hewan', pets.map((x) => ({ value: x.id, label: x.nama_hewan })))
    + selectField('Pilih layanan', 'id_layanan', services.map((x) => ({ value: x.id, label: x.nama + ' — ' + money(x.harga) })), svcId)
    + `<div class="grid2">${field('Tanggal', 'tanggal', 'date', today(), true, `min="${today()}"`)}${field('Jam', 'waktu', 'time', '09:00')}</div>`
    + `<div class="field"><label>Catatan tambahan</label><textarea name="catatan"></textarea></div>`;
  modal('Ajukan Booking', body, async (v) => { v.id_hewan = Number(v.id_hewan); v.id_layanan = Number(v.id_layanan); await api('/booking', { method: 'POST', body: JSON.stringify(v) }); }, 'Ajukan', { success: 'Booking diajukan. Tunggu konfirmasi admin.' });
}

async function addService(x = {}) {
  const body = field('Nama layanan', 'nama', 'text', x.nama || '') + `<div class="field"><label>Deskripsi</label><textarea name="deskripsi">${esc(x.deskripsi || '')}</textarea></div>`
    + `<div class="grid2">${field('Harga (Rp)', 'harga', 'number', x.harga ?? 0, true, 'min="0"')}${field('Durasi (menit)', 'durasi_menit', 'number', x.durasi_menit ?? 30, true, 'min="1"')}</div>`
    + `<div class="field"><label>Status</label><select name="aktif"><option value="true" ${x.aktif !== false ? 'selected' : ''}>Aktif</option><option value="false" ${x.aktif === false ? 'selected' : ''}>Nonaktif</option></select></div>`;
  modal(x.id ? 'Ubah Layanan' : 'Tambah Layanan', body, async (v) => { v.harga = Number(v.harga); v.durasi_menit = Number(v.durasi_menit); v.aktif = v.aktif === 'true'; await api('/layanan' + (x.id ? '/' + x.id : ''), { method: x.id ? 'PUT' : 'POST', body: JSON.stringify(v) }); });
}

async function addWalkIn() {
  const [p, h, l] = await Promise.all([api('/pelanggan?limit=100'), api('/hewan?limit=100'), api('/layanan?limit=100')]);
  const customers = p.data || [], pets = h.data || [], services = l.data || [];
  const body = selectField('Pelanggan', 'user_id', customers.map((x) => ({ value: x.id, label: x.nama }))) + `<div class="field"><label>Hewan</label><select name="id_hewan" required>${pets.map((x) => `<option value="${x.id}" data-owner="${x.user_id}">${esc(x.nama_hewan + ' — ' + (x.pemilik?.nama || ''))}</option>`).join('')}</select></div>`
    + selectField('Layanan', 'id_layanan', services.map((x) => ({ value: x.id, label: x.nama + ' — ' + money(x.harga) })))
    + `<div class="grid2">${field('Tanggal perawatan', 'tanggal_perawatan', 'date', today(), true, `max="${today()}"`)}${field('Jam', 'waktu', 'time', '09:00')}</div>`
    + `<div class="grid2">${field('Nama petugas', 'nama_petugas', 'text', state.user?.nama || '')}${field('Biaya (Rp)', 'biaya', 'number', '0', true, 'min="0"')}</div>`
    + `<div class="field"><label>Hasil / catatan perawatan</label><textarea name="hasil_pemeriksaan"></textarea></div>`;
  const m = modal('Catat Perawatan Walk-in', body, async (v) => { for (const k of ['user_id', 'id_hewan', 'id_layanan']) v[k] = Number(v[k]); v.biaya = Number(v.biaya); await api('/booking/walk-in', { method: 'POST', body: JSON.stringify(v) }); }, 'Simpan perawatan', { wide: true });
  const owner = m.querySelector('[name=user_id]'), pet = m.querySelector('[name=id_hewan]');
  const filter = () => { const opts = [...pet.options]; opts.forEach((o) => (o.hidden = o.dataset.owner !== owner.value)); const first = opts.find((o) => !o.hidden); if (first) pet.value = first.value; };
  owner.addEventListener('change', filter); filter();
}

async function finishBooking(id) {
  const b = state.cache.booking?.find((x) => x.id == id);
  if (!b) return;
  const body = `<div class="grid2">${field('Tanggal perawatan', 'tanggal_perawatan', 'date', today(), true, `max="${today()}"`)}${field('Nama petugas', 'nama_petugas', 'text', state.user?.nama || '')}</div>`
    + field('Biaya (Rp)', 'biaya', 'number', b.harga_saat_booking || 0, true, 'min="0"') + `<div class="field"><label>Hasil pemeriksaan / catatan</label><textarea name="hasil_pemeriksaan"></textarea></div>`;
  modal('Selesaikan Booking #' + id, body, async (v) => { v.id_booking = Number(id); v.id_hewan = b.id_hewan; v.id_layanan = b.id_layanan; v.biaya = Number(v.biaya); await api('/riwayat', { method: 'POST', body: JSON.stringify(v) }); }, 'Simpan riwayat', { success: 'Booking selesai dan riwayat tercatat.' });
}

async function detailPet(id) {
  const r = await api('/hewan/' + id);
  const d = r.data || {}, x = d.hewan || d, s = spec(x.jenis?.nama_jenis), rr = d.ringkasan_riwayat;
  viewModal('Detail Hewan', `<div class="detail-hero" style="background:${s.t}">${i3(s.f, 76, 'float')}<div><h4>${esc(x.nama_hewan)}</h4><span class="badge">${esc(x.jenis?.nama_jenis || '-')}</span></div></div>
    <div class="detail-grid"><div><small>Pemilik</small><b>${esc(x.pemilik?.nama || 'Anda')}</b></div><div><small>Ras</small><b>${esc(x.ras || '-')}</b></div><div><small>Kelamin</small><b>${esc(x.jenis_kelamin || '-')}</b></div><div><small>Umur</small><b>${esc(x.umur || '-')}</b></div><div><small>Berat</small><b>${x.berat_kg ? esc(x.berat_kg) + ' kg' : '-'}</b></div><div><small>Warna</small><b>${esc(x.warna || '-')}</b></div>
    ${rr ? `<div><small>Total perawatan</small><b>${rr.jumlah ?? 0}×</b></div><div><small>Total biaya</small><b>${money(rr.total_biaya)}</b></div>` : ''}</div>
    <p class="detail-note">${esc(x.catatan || 'Tidak ada catatan khusus.')}</p>`);
}

function typeModal(x = {}) {
  // Maskot di kepala modal agar konsisten dengan gaya stiker halaman lain.
  const mascot = `<div class="modal-mascot">${i3('paw_prints', 56, 'float')}<b>${x.id ? 'Perbarui kategori hewan' : 'Kategori baru untuk klinik'}</b><small>Misal: Kucing, Anjing, Kelinci, Burung.</small></div>`;
  return modal(x.id ? 'Ubah Jenis Hewan' : 'Tambah Jenis Hewan', mascot + field('Nama jenis', 'nama_jenis', 'text', x.nama_jenis || '') + `<div class="field"><label>Deskripsi</label><textarea name="deskripsi">${esc(x.deskripsi || '')}</textarea></div>`,
    async (v) => api('/jenis-hewan' + (x.id ? '/' + x.id : ''), { method: x.id ? 'PUT' : 'POST', body: JSON.stringify(v) }), 'Simpan', { success: x.id ? 'Jenis hewan diperbarui.' : 'Jenis hewan ditambahkan.' });
}

function detailType(id) {
  const x = state.cache.jenis?.find((y) => y.id == id);
  if (!x) return;
  const s = spec(x.nama_jenis);
  viewModal('Detail Jenis Hewan', `<div class="detail-hero" style="background:${s.t}">${i3(s.f, 76, 'float')}<div><h4>${esc(x.nama_jenis)}</h4><span class="badge">${Number(x.jumlah_hewan || 0)} hewan terdaftar</span></div></div>
    <div class="detail-grid"><div><small>Dibuat</small><b>${date(x.created_at)}</b></div><div><small>Diperbarui</small><b>${date(x.updated_at)}</b></div></div>
    <p class="detail-note">${esc(x.deskripsi || 'Belum ada deskripsi.')}</p>`);
}

function detailService(id) {
  const x = state.cache.layanan?.find((y) => y.id == id);
  if (!x) return;
  const s = svc(x.nama);
  viewModal('Detail Layanan', `<div class="detail-hero" style="background:${s.t}">${i3(s.f, 76, 'float')}<div><h4>${esc(x.nama)}</h4>${x.aktif ? '<span class="badge done">Aktif</span>' : '<span class="badge cancel">Nonaktif</span>'}</div></div>
    <div class="detail-grid"><div><small>Harga</small><b>${money(x.harga)}</b></div><div><small>Durasi</small><b>${x.durasi_menit} menit</b></div><div><small>Dibuat</small><b>${date(x.created_at)}</b></div><div><small>Diperbarui</small><b>${date(x.updated_at)}</b></div></div>
    <p class="detail-note">${esc(x.deskripsi || 'Belum ada deskripsi.')}</p>`);
}

function detailBooking(id) {
  const b = state.cache.booking?.find((x) => x.id == id);
  if (!b) return;
  const s = svc(b.layanan?.nama);
  viewModal('Detail Booking #' + b.id, `<div class="detail-hero" style="background:${s.t}">${i3(s.f, 76, 'float')}<div><h4>${esc(b.layanan?.nama || '-')}</h4>${badge(b.status)}</div></div>
    <div class="detail-grid"><div><small>Pelanggan</small><b>${esc(b.pelanggan?.nama || 'Saya')}</b></div><div><small>Hewan</small><b>${esc(b.hewan?.nama_hewan || '-')}</b></div><div><small>Tanggal</small><b>${date(b.tanggal)}</b></div><div><small>Jam</small><b>${esc(b.waktu)}</b></div><div><small>Harga</small><b>${money(b.harga_saat_booking)}</b></div><div><small>Sumber</small><b>${b.sumber === 'walk_in' ? 'Walk-in' : 'Online'}</b></div></div>
    ${b.catatan ? `<p class="detail-note">${icon('message-square', 15)} Catatan pelanggan: ${esc(b.catatan)}</p>` : ''}
    ${b.catatan_penolakan ? `<p class="detail-note bad">${icon('alert-circle', 15)} Alasan penolakan dari admin: ${esc(b.catatan_penolakan)}</p>` : ''}`);
}

// Dialog penolakan booking: admin wajib menulis catatan yang akan terbaca oleh pelanggan.
function rejectModal(id, prefill = '') {
  const b = state.cache.booking?.find((x) => x.id == id);
  const when = b ? `${date(b.tanggal)} pukul ${b.waktu}` : 'waktu tersebut';
  const reasons = [
    ['Jadwal bertabrakan', `Jadwal pada ${when} bertabrakan dengan booking lain. Silakan ajukan jadwal di waktu yang berbeda.`],
    ['Petugas tidak tersedia', 'Petugas atau dokter hewan tidak tersedia pada waktu tersebut. Silakan pilih waktu lain.'],
    ['Layanan penuh', 'Kuota layanan pada hari tersebut sudah penuh. Silakan pilih tanggal lain.'],
  ];
  const m = modal('Tolak Booking #' + id,
    `${b ? `<div class="reject-ctx">${icon('calendar-x', 16)}<span>${esc(b.hewan?.nama_hewan || '')} · ${esc(b.layanan?.nama || '')} · ${when}</span></div>` : ''}
    <div class="field"><label>Catatan penolakan (dikirim ke pelanggan)</label><div class="quick-reasons">${reasons.map(([l, t]) => `<button type="button" class="qr" data-reason="${esc(t)}">${esc(l)}</button>`).join('')}</div>
    <textarea name="catatan_penolakan" required maxlength="500" placeholder="Contoh: Jadwal pada jam tersebut sudah terisi. Silakan pilih jadwal lain.">${esc(prefill)}</textarea></div>`,
    async (v) => api(`/booking/${id}/status`, { method: 'PATCH', body: JSON.stringify({ status: 'Ditolak', catatan_penolakan: v.catatan_penolakan }) }),
    'Kirim penolakan', { success: 'Booking ditolak dan catatan terkirim ke pelanggan.' });
  $$('[data-reason]', m).forEach((r) => (r.onclick = () => { const t = $('textarea', m); t.value = r.dataset.reason; t.focus(); }));
  return m;
}

function applySvcFilter() {
  const q = ($('#svc-q')?.value || '').toLowerCase().trim();
  $('[data-clear-svc]')?.toggleAttribute('hidden', !q);
  let shown = 0, total = 0;
  $$('.svc-card[data-q]').forEach((el) => { total++; const ok = !q || el.dataset.q.includes(q); el.hidden = !ok; if (ok) shown++; });
  $('#svc-none')?.classList.toggle('show', total > 0 && shown === 0);
  const c = $('#svc-count');
  if (c) c.textContent = q ? `${shown} dari ${total} layanan` : `${total} layanan`;
}

async function action(a, id, el) {
  if (a === 'new-booking') return newBooking(el?.dataset.svc || '');
  if (a === 'walkin') return addWalkIn();
  if (a === 'add-pet') return addPet();
  if (a === 'edit-pet') { const x = state.cache.hewan.find((x) => x.id == id); return addPet(x?.user_id, x); }
  if (a === 'detail-pet') return detailPet(id);
  if (a === 'add-service') return addService();
  if (a === 'edit-service') return addService(state.cache.layanan.find((x) => x.id == id));
  if (a === 'detail-service') return detailService(id);
  if (a === 'detail-type') return detailType(id);
  if (a === 'edit-type') return typeModal(state.cache.jenis.find((x) => x.id == id));
  if (a === 'detail-booking') return detailBooking(id);
  if (a === 'add-customer') {
    return modal('Tambah Pelanggan', field('Nama pelanggan', 'nama') + field('Email', 'email', 'email') + field('Password awal', 'password', 'password', '', true, 'minlength="8"') + field('Telepon', 'telepon', 'tel', '', false) + `<div class="field"><label>Alamat</label><textarea name="alamat"></textarea></div>`, async (v) => api('/pelanggan', { method: 'POST', body: JSON.stringify(v) }), 'Simpan', { success: 'Pelanggan ditambahkan.' });
  }
  if (a === 'add-type') return typeModal();
  if (a === 'booking-status') {
    const st = el.dataset.status;
    if (st === 'Ditolak') return rejectModal(id);
    if (st === 'Dibatalkan' && !(await ask('Batalkan booking?', 'Booking ini akan dibatalkan dan tidak dapat diaktifkan kembali.', 'Ya, batalkan'))) return;
    try {
      await api(`/booking/${id}/status`, { method: 'PATCH', body: JSON.stringify({ status: st }) });
    } catch (x) {
      // Jadwal bentrok: arahkan admin langsung menulis catatan penolakan.
      if (st === 'Dikonfirmasi' && /bertabrakan/i.test(x.message)) {
        toast('Jadwal bertabrakan dengan booking lain. Tolak booking dan kirim catatan ke pelanggan.', true);
        const b = state.cache.booking?.find((y) => y.id == id);
        return rejectModal(id, b ? `Jadwal pada ${date(b.tanggal)} pukul ${b.waktu} bertabrakan dengan booking lain. Silakan ajukan jadwal di waktu yang berbeda.` : '');
      }
      throw x;
    }
    toast(st === 'Dikonfirmasi' ? 'Booking dikonfirmasi.' : 'Status booking diperbarui.');
    return loadPage();
  }
  if (a === 'finish-booking') return finishBooking(id);
  const del = {
    'delete-service': ['Hapus layanan?', 'Layanan akan dihapus atau dinonaktifkan jika sudah pernah dipakai.', '/layanan/', 'Layanan diperbarui.'],
    'delete-type': ['Hapus jenis hewan?', 'Jenis yang masih dipakai hewan tidak dapat dihapus.', '/jenis-hewan/', 'Jenis hewan dihapus.'],
    'delete-pet': ['Hapus data hewan?', 'Data hewan ini akan dihapus dan tidak dapat dikembalikan.', '/hewan/', 'Data hewan dihapus.'],
  }[a];
  if (del && (await ask(del[0], del[1]))) { await api(del[2] + id, { method: 'DELETE' }); toast(del[3]); loadPage(); }
}

/* ---------- Event global ---------- */
function render() { if (!state.token || !state.user) { landingView(); return; } if (!navItems().some((x) => x[0] === state.page)) state.page = 'dashboard'; loadPage(); }

document.addEventListener('click', async (e) => {
  const fst = e.target.closest('[data-filter-status]');
  if (fst) { state.filters.booking.status = fst.dataset.filterStatus; syncFilterBar('booking'); refreshResults('booking'); return; }
  if (e.target.closest('[data-filter-reset]')) { const k = state.page; if (state.filters[k]) { state.filters[k] = freshFilters()[k]; syncFilterBar(k); refreshResults(k); } return; }
  if (e.target.closest('[data-clear-svc]')) { $('#svc-q').value = ''; applySvcFilter(); $('#svc-q').focus(); return; }
  const view = e.target.closest('[data-view]');
  if (view) { state.petView = view.dataset.view; localStorage.setItem('petcare_view', state.petView); $('#pet-view').className = 'view-' + state.petView; $$('.seg button').forEach((b) => b.classList.toggle('on', b === view)); return; }
  if (e.target.closest('[data-clear-pet]')) { $('#pet-q').value = ''; applyPetFilter(); $('#pet-q').focus(); return; }
  const clr = e.target.closest('[data-clear]');
  if (clr) { const t = clr.closest('.tbl'); $('[data-table-search]', t).value = ''; applyTableFilter(t); return; }
  const p = e.target.closest('[data-page]');
  if (p) { goto(p.dataset.page); return; }
  const b = e.target.closest('[data-action]');
  if (b) { try { await action(b.dataset.action, b.dataset.id, b); } catch (x) { toast(x.message, true); } return; }
  if (e.target.closest('#logout')) { try { await api('/auth/logout', { method: 'POST' }); } catch {} logout(); toast('Anda telah keluar.'); return; }
  if (e.target.closest('#mobile-menu')) { toggleSidebar(); return; }
  if (e.target.closest('#side-close') || e.target.closest('#sidebar-overlay')) closeDrawer();
});
document.addEventListener('keydown', (e) => {
  if (e.key === 'Escape') { const m = $$('.modal-backdrop').pop(); if (m) closeModal(m); else closeDrawer(); return; }
  if ((e.key === 'Enter' || e.key === ' ') && e.target.matches('.pet-card')) { e.preventDefault(); e.target.click(); }
  if (e.key === 'Enter' && e.target.id === 'switch-auth') e.target.click();
});
document.addEventListener('input', (e) => {
  if (e.target.matches('[data-table-search]')) applyTableFilter(e.target.closest('.tbl'));
  if (e.target.id === 'pet-q') applyPetFilter();
  if (e.target.id === 'svc-q') applySvcFilter();
});
document.addEventListener('change', (e) => {
  if (e.target.matches('[data-table-filter]')) applyTableFilter(e.target.closest('.tbl'));
  if (e.target.id === 'pet-jenis') applyPetFilter();
  if (e.target.matches('[data-filter-date]')) {
    const k = state.page, key = e.target.dataset.filterDate;
    if (!state.filters[k]) return;
    state.filters[k][key] = e.target.value;
    const f = state.filters[k];
    if (f.dari && f.sampai && f.dari > f.sampai) { toast('Tanggal awal tidak boleh setelah tanggal akhir.', true); f[key] = ''; syncFilterBar(k); return; }
    syncFilterBar(k); refreshResults(k);
  }
  if (e.target.id === 'profile-photo') uploadProfilePhoto(e.target.files[0]);
});
window.addEventListener('resize', () => { if (!isMobile()) closeDrawer(); });

async function uploadProfilePhoto(file) {
  if (!file) return;
  if (file.size > 2 * 1024 * 1024) { toast('Ukuran foto maksimal 2 MB.', true); return; }
  const fd = new FormData(); fd.append('foto', file);
  try {
    const r = await fetch('/api/auth/profil/foto', { method: 'POST', headers: { Authorization: 'Bearer ' + state.token }, body: fd });
    const j = await r.json();
    if (!r.ok) throw new Error(j.pesan || 'Unggah foto gagal.');
    state.user = j.data; localStorage.setItem('petcare_user', JSON.stringify(state.user));
    toast('Foto profil diperbarui.'); $('#layout').remove(); loadPage();
  } catch (x) { toast(x.message, true); }
}
document.addEventListener('submit', async (e) => {
  if (e.target.id !== 'profile-form') return;
  e.preventDefault();
  const btn = $('.btn', e.target); btn.disabled = true;
  const v = Object.fromEntries(new FormData(e.target));
  try {
    const r = await api('/auth/profil', { method: 'PUT', body: JSON.stringify(v) });
    state.user = r.data; localStorage.setItem('petcare_user', JSON.stringify(state.user));
    toast('Profil diperbarui.');
  } catch (x) { toast(x.message, true); }
  btn.disabled = false;
});

render();
// Lucide dimuat defer: gambar ulang ikon begitu skrip siap.
document.addEventListener('DOMContentLoaded', icons);
window.addEventListener('load', icons);
