// Bagian CRUD Pelanggan dan CRUD Layanan

async function pagePelanggan() {
  const d = (await api('/pelanggan?limit=100')).data || [];
  return `<div class="welcome"><div><h2>Data Pelanggan</h2><p>Kelola data pemilik hewan. Data hewan dikelola pada menu Data Hewan.</p></div><button class="btn" data-action="add-customer">${icon('user-plus')} Tambah pelanggan</button></div>
    ${table(['Nama', 'Email', 'Telepon', 'Alamat'], d.map((x) => `<tr><td><div class="cell-pet"><span class="avatar sm">${esc((x.nama || '?').charAt(0).toUpperCase())}</span><b>${esc(x.nama)}</b></div></td><td>${esc(x.email)}</td><td>${esc(x.telepon || '-')}</td><td>${esc(x.alamat || '-')}</td></tr>`).join(''), 'Belum ada pelanggan.')}`;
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

async function addService(x = {}) {
  const body = field('Nama layanan', 'nama', 'text', x.nama || '') + `<div class="field"><label>Deskripsi</label><textarea name="deskripsi">${esc(x.deskripsi || '')}</textarea></div>`
    + `<div class="grid2">${field('Harga (Rp)', 'harga', 'number', x.harga ?? 0, true, 'min="0"')}${field('Durasi (menit)', 'durasi_menit', 'number', x.durasi_menit ?? 30, true, 'min="1"')}</div>`
    + `<div class="field"><label>Status</label><select name="aktif"><option value="true" ${x.aktif !== false ? 'selected' : ''}>Aktif</option><option value="false" ${x.aktif === false ? 'selected' : ''}>Nonaktif</option></select></div>`;
  modal(x.id ? 'Ubah Layanan' : 'Tambah Layanan', body, async (v) => { v.harga = Number(v.harga); v.durasi_menit = Number(v.durasi_menit); v.aktif = v.aktif === 'true'; await api('/layanan' + (x.id ? '/' + x.id : ''), { method: x.id ? 'PUT' : 'POST', body: JSON.stringify(v) }); });
}

function detailService(id) {
  const x = state.cache.layanan?.find((y) => y.id == id);
  if (!x) return;
  const s = svc(x.nama);
  viewModal('Detail Layanan', `<div class="detail-hero" style="background:${s.t}">${i3(s.f, 76, 'float')}<div><h4>${esc(x.nama)}</h4>${x.aktif ? '<span class="badge done">Aktif</span>' : '<span class="badge cancel">Nonaktif</span>'}</div></div>
    <div class="detail-grid"><div><small>Harga</small><b>${money(x.harga)}</b></div><div><small>Durasi</small><b>${x.durasi_menit} menit</b></div><div><small>Dibuat</small><b>${date(x.created_at)}</b></div><div><small>Diperbarui</small><b>${date(x.updated_at)}</b></div></div>
    <p class="detail-note">${esc(x.deskripsi || 'Belum ada deskripsi.')}</p>`);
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

// Event & action untuk pelanggan dan layanan:
// - action: add-customer, add-service, edit-service, detail-service, delete-service
// - input: #svc-q -> applySvcFilter()
