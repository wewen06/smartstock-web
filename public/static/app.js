(() => {
    'use strict';

    /* ============================================================
       Helper
       ============================================================ */
    const $ = (id) => document.getElementById(id);
    const root = document.documentElement;
    const clamp = (n, min = 0, max = 100) => Math.min(max, Math.max(min, n));

    const esc = (s) =>
        String(s ?? '').replace(/[&<>"']/g, (c) =>
            ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));

    const timeAgo = (value) => {
        const d = new Date(value);
        if (isNaN(d)) return '-';
        const s = Math.max(0, Math.round((Date.now() - d) / 1000));
        if (s < 45) return 'baru saja';
        const m = Math.round(s / 60);
        if (m < 60) return m + ' mnt lalu';
        const h = Math.round(m / 60);
        if (h < 24) return h + ' jam lalu';
        return d.toLocaleDateString('id-ID', { day: 'numeric', month: 'short' });
    };

    const cssVar = (name) => getComputedStyle(root).getPropertyValue(name).trim();

    /* ============================================================
       Konfigurasi ambang batas
       ============================================================ */
    const LIMIT = {
        a: { max: 4, rop: 3, slow: 2 },
        b: { max: 4, safety: 2 },
        fillWarn: { a: 70, b: 75 },
        fillDanger: 90,
    };

    /* ============================================================
       Tema (light / dark)
       ============================================================ */
    $('theme-toggle').addEventListener('click', () => {
        const dark = root.getAttribute('data-theme') === 'dark';
        if (dark) root.removeAttribute('data-theme');
        else root.setAttribute('data-theme', 'dark');
        try { localStorage.setItem('theme', dark ? 'light' : 'dark'); } catch (e) {}
        restyleChart();
    });

    /* ============================================================
       Sidebar, avatar, jam, scrollspy
       ============================================================ */
    const sidebar = $('sidebar');
    $('menu-btn').addEventListener('click', () => sidebar.classList.toggle('open'));
    $('scrim').addEventListener('click', () => sidebar.classList.remove('open'));

    const userName = ($('user-name').textContent || '').trim();
    $('user-avatar').textContent = (userName[0] || 'O').toUpperCase();

    function tickClock() {
        const now = new Date();
        const tgl = now.toLocaleDateString('id-ID', { weekday: 'long', day: 'numeric', month: 'long', year: 'numeric' });
        const jam = now.toLocaleTimeString('id-ID', { hour: '2-digit', minute: '2-digit' });
        $('clock').textContent = tgl + ' \u00B7 ' + jam;
    }
    tickClock();
    setInterval(tickClock, 15000);

    const navLinks = [...document.querySelectorAll('.nav-item[href^="#"]')];
    const spyTargets = navLinks
        .map((link) => ({ link, el: document.querySelector(link.getAttribute('href')) }))
        .filter((t) => t.el);

    let forcedId = null; // menu yang baru diklik (dipakai kalau halaman tidak bisa scroll sampai ke section-nya)

    function setActiveNav(id) {
        navLinks.forEach((l) => l.classList.toggle('active', l.getAttribute('href') === '#' + id));
    }

    function updateSpy() {
        if (!spyTargets.length) return;
        if (forcedId) { setActiveNav(forcedId); return; }

        const doc = document.documentElement;
        const atBottom = window.innerHeight + window.scrollY >= doc.scrollHeight - 4;

        let current = spyTargets[0];
        if (atBottom) {
            // Sudah mentok di bawah: section terakhir (RFID) yang aktif
            current = spyTargets[spyTargets.length - 1];
        } else {
            let bestTop = -Infinity;
            spyTargets.forEach((t) => {
                const top = t.el.getBoundingClientRect().top;
                if (top <= 140 && top > bestTop + 1) { bestTop = top; current = t; }
            });
        }
        setActiveNav(current.el.id);
    }

    navLinks.forEach((l) => {
        l.addEventListener('click', () => {
            sidebar.classList.remove('open');
            const id = l.getAttribute('href').slice(1);
            if (spyTargets.some((t) => t.el.id === id)) {
                forcedId = id;
                setActiveNav(id);
            }
        });
    });

    // Scroll manual oleh pengguna melepas pilihan klik, lalu scrollspy aktif lagi
    ['wheel', 'touchstart', 'keydown'].forEach((evt) =>
        window.addEventListener(evt, () => { forcedId = null; }, { passive: true }));

    window.addEventListener('scroll', updateSpy, { passive: true });
    window.addEventListener('resize', updateSpy);
    updateSpy();

    /* ============================================================
       Toast
       ============================================================ */
    function toast(message, type = 'success') {
        const el = document.createElement('div');
        el.className = 'toast ' + type;
        el.innerHTML =
            '<svg class="icon"><use href="#' + (type === 'error' ? 'i-x' : 'i-check') + '"/></svg><span>' + esc(message) + '</span>';
        $('toasts').appendChild(el);
        setTimeout(() => {
            el.classList.add('out');
            setTimeout(() => el.remove(), 260);
        }, 3500);
    }

    /* ============================================================
       Koneksi SSE
       ============================================================ */
    const connDot = $('conn-dot');
    const connText = $('conn-text');
    let evtSource = null;
    let retryTimer = null;
    let lastTelemetryAt = null;

    function setConn(online, text) {
        connDot.className = 'dot ' + (online ? 'online' : 'offline');
        connText.textContent = text;
    }

    function connectSSE() {
        clearTimeout(retryTimer);
        if (evtSource) evtSource.close();
        evtSource = new EventSource('/api/stream');

        evtSource.onopen = () => setConn(true, 'Sistem Online');

        evtSource.onmessage = (event) => {
            try {
                const data = JSON.parse(event.data);
                if (data.stok_a !== undefined) updateTelemetri(data);
                else if (data.event) handleEvent(data);
            } catch (e) {
                console.error('Parse error:', e);
            }
        };

        evtSource.onerror = () => {
            setConn(false, 'Koneksi Terputus');
            evtSource.close(); // cegah reconnect ganda dari EventSource
            retryTimer = setTimeout(connectSSE, 5000);
        };
    }

    function handleEvent(e) {
        if (['A_MAX', 'B_PENUH', 'REORDER'].includes(e.event)) {
            refreshAlarm();
        } else if (e.event === 'RFID_TAG') {
            const uid = String(e.detail || '').split(':').pop();
            toast('Tag RFID terbaca: ' + uid, 'success');
            refreshBarang();
        }
    }

    function tickLastUpdate() {
        if (!lastTelemetryAt) return;
        const s = Math.round((Date.now() - lastTelemetryAt) / 1000);
        $('last-update').textContent = s < 5 ? 'Diperbarui baru saja' : 'Diperbarui ' + s + ' dtk lalu';
    }
    setInterval(tickLastUpdate, 1000);

    /* ============================================================
       Telemetri
       ============================================================ */
    const lastVal = {};

    function fmt(v, decimals) {
        return decimals ? v.toFixed(decimals) : String(Math.round(v));
    }

    function animateValue(el, from, to, duration = 700) {
        cancelAnimationFrame(el._raf);
        const decimals = Number.isInteger(to) ? 0 : 1;
        if (from === to) { el.textContent = fmt(to, decimals); return; }
        let t0 = null;
        const step = (ts) => {
            if (!t0) t0 = ts;
            const p = Math.min((ts - t0) / duration, 1);
            const eased = p === 1 ? 1 : 1 - Math.pow(2, -10 * p);
            el.textContent = fmt(from + (to - from) * eased, decimals);
            if (p < 1) el._raf = requestAnimationFrame(step);
        };
        el._raf = requestAnimationFrame(step);
    }

    function setNumber(id, value) {
        const prev = lastVal[id] ?? value;
        animateValue($(id), prev, value);
        lastVal[id] = value;
    }

    function stockState(room, v) {
        if (room === 'a') {
            if (v >= LIMIT.a.max) return ['danger', 'Penuh'];
            if (v <= LIMIT.a.rop) return ['warn', 'Isi ulang'];
            return ['ok', 'Normal'];
        }
        if (v < LIMIT.b.safety) return ['danger', 'Di bawah minimum'];
        return ['ok', 'Normal'];
    }

    function fillState(room, v) {
        if (v >= LIMIT.fillDanger) return ['danger', 'Hampir penuh'];
        if (v >= LIMIT.fillWarn[room]) return ['warn', 'Waspada'];
        return ['ok', 'Aman'];
    }

    function paint(id, pct, [state, label]) {
        $('card-' + id).dataset.state = state;
        const bar = $('bar-' + id);
        bar.style.width = clamp(pct) + '%';
        bar.className = 'meter-fill is-' + state;
        const badge = $('badge-' + id);
        badge.textContent = label;
        badge.className = 'badge badge-' + state;
    }

    function setChip(id, text, tone) {
        const el = $(id);
        el.textContent = text || '-';
        el.className = 'chip' + (tone ? ' chip-' + tone : '');
    }

    const SYNONYM = {
        konveyor: {
            on: ['on', 'nyala', 'hidup', 'run', 'running', 'jalan'],
            off: ['off', 'mati', 'stop', 'stopped', 'berhenti'],
        },
    };

    // Kecepatan konveyor mengikuti stok A: < 2 penuh, 2 melambat, 3 paling pelan, 4 berhenti
    function kecepatanKonveyor(t) {
        const on = SYNONYM.konveyor.on.includes(String(t.konveyor || '').toLowerCase());
        if (!on) return ['Berhenti', ''];
        if (String(t.mode || '').toUpperCase() === 'MANUAL') return ['Manual', 'info'];
        if (t.stok_a < LIMIT.a.slow) return ['Penuh', 'success'];
        if (t.stok_a >= LIMIT.a.max - 1) return ['Paling pelan', 'warning'];
        return ['Melambat', 'warning'];
    }

    function syncControls(t) {
        const cur = {
            mode: String(t.mode || '').toLowerCase(),
            konveyor: String(t.konveyor || '').toLowerCase(),
        };
        document.querySelectorAll('.seg button[data-topik]').forEach((btn) => {
            const { topik, nilai } = btn.dataset;
            const accepted = (SYNONYM[topik] && SYNONYM[topik][nilai]) || [nilai];
            btn.classList.toggle('active', accepted.includes(cur[topik]));
        });
    }

    function updateTelemetri(t) {
        lastTelemetryAt = Date.now();
        tickLastUpdate();

        // Stok
        setNumber('stok-a', t.stok_a);
        setNumber('stok-b', t.stok_b);
        paint('a', (t.stok_a / LIMIT.a.max) * 100, stockState('a', t.stok_a));
        paint('b', (t.stok_b / LIMIT.b.max) * 100, stockState('b', t.stok_b));

        // Kapasitas
        setNumber('fill-a', t.fill_a);
        setNumber('fill-b', t.fill_b);
        paint('fill-a', t.fill_a, fillState('a', t.fill_a));
        paint('fill-b', t.fill_b, fillState('b', t.fill_b));

        // Status sistem
        const mode = String(t.mode || '').toUpperCase();
        setChip('mode', mode, mode === 'AUTO' ? 'success' : 'warning');

        const konv = String(t.konveyor || '').toLowerCase();
        setChip('konveyor', t.konveyor, SYNONYM.konveyor.on.includes(konv) ? 'success' : '');

        const [kecLabel, kecTone] = kecepatanKonveyor(t);
        setChip('kecepatan', kecLabel, kecTone);

        const terbuka = String(t.pintu || '').toLowerCase() === 'terbuka';
        setChip('pintu', t.pintu, terbuka ? 'success' : 'warning');

        const il = String(t.interlock || '').trim();
        const interlockAman = il === '' || il === '-' || il.toLowerCase() === 'none';
        setChip('interlock', interlockAman ? 'Aman' : il.replace(/_/g, ' ').replace(/\+/g, ' + '), interlockAman ? 'success' : 'danger');

        syncControls(t);
    }

    /* ============================================================
       Kontrol manual
       ============================================================ */
    const CMD_LABEL = { mode: 'Mode', konveyor: 'Konveyor' };

    async function kirimCmd(btn) {
        const { topik, nilai } = btn.dataset;
        const group = btn.closest('.seg');
        group.classList.add('busy');
        btn.classList.add('loading');
        try {
            const res = await fetch('/api/cmd', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                    'X-Csrf-Token': (document.querySelector('meta[name="csrf-token"]') || {}).content || '',
                },
                body: JSON.stringify({ topik, nilai }),
            });
            const data = await res.json().catch(() => ({}));
            if (!res.ok) throw new Error(data.error || 'Perintah ditolak');
            toast((CMD_LABEL[topik] || topik) + ' \u2192 ' + nilai.toUpperCase() + ' terkirim', 'success');
        } catch (e) {
            toast('Gagal mengirim perintah: ' + e.message, 'error');
        } finally {
            btn.classList.remove('loading');
            group.classList.remove('busy');
        }
    }

    document.addEventListener('click', (e) => {
        const btn = e.target.closest('.seg button[data-topik]');
        if (btn) kirimCmd(btn);
    });

    /* ============================================================
       Alarm
       ============================================================ */
    const ALARM_LABEL = {
        A_MAX: 'Ruang A penuh, gerbang ditutup',
        B_PENUH: 'Ruang B hampir penuh',
        REORDER: 'Stok B di bawah minimum, perlu reorder',
    };

    async function refreshAlarm() {
        try {
            const res = await fetch('/api/alarm?limit=5');
            const list = await res.json();
            const el = $('alarm-list');
            const count = $('alarm-count');

            if (!list || list.length === 0) {
                count.textContent = '0';
                count.classList.remove('has');
                el.innerHTML =
                    '<div class="ok-state"><svg class="icon"><use href="#i-check"/></svg>' +
                    '<span>Semua sistem berjalan normal.</span></div>';
                return;
            }

            count.textContent = list.length;
            count.classList.add('has');
            el.innerHTML = list.map((a) => {
                const nilai = a.nilai != null ? String(Math.round(Number(a.nilai) * 10) / 10) : '-';
                const ruang = a.ruang ? 'Ruang ' + esc(a.ruang) : 'Sistem';
                return '<div class="alarm">' +
                    '<div class="alarm-ico"><svg class="icon"><use href="#i-alert"/></svg></div>' +
                    '<div class="alarm-body"><strong>' + esc(ALARM_LABEL[a.jenis] || String(a.jenis).replace(/_/g, ' ')) + '</strong>' +
                    '<span>' + ruang + ' &middot; nilai ' + nilai + '</span></div>' +
                    '<div class="alarm-time">' + timeAgo(a.waktu) + '</div>' +
                    '</div>';
            }).join('');
        } catch (e) {}
    }

    /* ============================================================
       Pelacakan RFID
       ============================================================ */
    let barangData = [];

    function renderBarang() {
        const el = $('barang-list');
        const q = $('rfid-search').value.trim().toLowerCase();
        const rows = barangData.filter((b) =>
            !q || String(b.tag_id).toLowerCase().includes(q) || String(b.lokasi).toLowerCase().includes(q));

        $('rfid-count').textContent = barangData.length;

        if (barangData.length === 0) {
            el.innerHTML = '<div class="ok-state"><span>Belum ada barang yang dipindai.</span></div>';
            return;
        }
        if (rows.length === 0) {
            el.innerHTML = '<div class="ok-state"><span>Tidak ada hasil untuk &ldquo;' + esc(q) + '&rdquo;.</span></div>';
            return;
        }

        el.innerHTML =
            '<table><thead><tr><th>Tag ID</th><th>Lokasi Terakhir</th><th>Status</th><th>Waktu Update</th></tr></thead><tbody>' +
            rows.map((b) => {
                const aktif = String(b.status).toLowerCase() === 'aktif';
                const waktu = new Date(b.update_at);
                return '<tr>' +
                    '<td class="tag-id">' + esc(b.tag_id) + '</td>' +
                    '<td>' + esc(b.lokasi || '-') + '</td>' +
                    '<td><span class="badge ' + (aktif ? 'badge-ok' : '') + '">' + esc(b.status) + '</span></td>' +
                    '<td class="muted" title="' + esc(waktu.toLocaleString('id-ID')) + '">' + timeAgo(b.update_at) + '</td>' +
                    '</tr>';
            }).join('') +
            '</tbody></table>';
    }

    async function refreshBarang() {
        try {
            const res = await fetch('/api/barang');
            barangData = (await res.json()) || [];
            renderBarang();
        } catch (e) {}
    }
    $('rfid-search').addEventListener('input', renderBarang);

    /* ============================================================
       Grafik tren
       ============================================================ */
    let chart = null;

    if (window.Chart) {
        Chart.defaults.font.family = "'Inter', system-ui, sans-serif";
        Chart.defaults.font.size = 12;
    }

    function gradient(rgb) {
        return (context) => {
            const { ctx, chartArea } = context.chart;
            if (!chartArea) return 'transparent';
            const g = ctx.createLinearGradient(0, chartArea.top, 0, chartArea.bottom);
            g.addColorStop(0, 'rgba(' + rgb + ', .22)');
            g.addColorStop(1, 'rgba(' + rgb + ', 0)');
            return g;
        };
    }

    function restyleChart() {
        if (!chart) return;
        const grid = cssVar('--border');
        const tick = cssVar('--text-3');
        chart.options.scales.x.ticks.color = tick;
        chart.options.scales.y.ticks.color = tick;
        chart.options.scales.y.grid.color = grid;
        chart.options.plugins.legend.labels.color = cssVar('--text-2');
        chart.update('none');
    }

    async function loadGrafik() {
        try {
            const res = await fetch('/api/telemetri');
            const list = await res.json();
            const empty = $('chart-empty');

            if (!list || list.length === 0) {
                empty.classList.add('show');
                return;
            }
            empty.classList.remove('show');

            const labels = list.map((t) =>
                new Date(t.waktu).toLocaleTimeString('id-ID', { hour: '2-digit', minute: '2-digit' }));
            const stokA = list.map((t) => t.stok_a);
            const stokB = list.map((t) => t.stok_b);

            // Update data tanpa membuat ulang grafik
            if (chart) {
                chart.data.labels = labels;
                chart.data.datasets[0].data = stokA;
                chart.data.datasets[1].data = stokB;
                chart.update('none');
                return;
            }

            const dataset = (label, data, color, rgb) => ({
                label, data,
                borderColor: color, backgroundColor: gradient(rgb),
                borderWidth: 2.5, tension: 0.35, fill: true,
                pointRadius: 0, pointHoverRadius: 5,
                pointHoverBackgroundColor: color, pointHoverBorderColor: '#fff', pointHoverBorderWidth: 2,
            });

            chart = new Chart($('chart-stok').getContext('2d'), {
                type: 'line',
                data: {
                    labels,
                    datasets: [
                        dataset('Ruang A', stokA, '#2563eb', '37, 99, 235'),
                        dataset('Ruang B', stokB, '#8b5cf6', '139, 92, 246'),
                    ],
                },
                options: {
                    responsive: true,
                    maintainAspectRatio: false,
                    interaction: { mode: 'index', intersect: false },
                    plugins: {
                        legend: {
                            position: 'top', align: 'start',
                            labels: { usePointStyle: true, pointStyle: 'circle', boxWidth: 8, boxHeight: 8, padding: 18, font: { weight: '600' } },
                        },
                        tooltip: {
                            backgroundColor: '#0f172a', titleColor: '#fff', bodyColor: '#e2e8f0',
                            padding: 12, cornerRadius: 10, boxPadding: 6, usePointStyle: true,
                        },
                    },
                    scales: {
                        x: { grid: { display: false }, border: { display: false }, ticks: { maxTicksLimit: 8, maxRotation: 0 } },
                        y: { beginAtZero: true, border: { display: false }, grid: {}, ticks: { precision: 0, padding: 8 } },
                    },
                },
            });
            restyleChart();
        } catch (e) {}
    }

    /* ============================================================
       Inisialisasi
       ============================================================ */
    async function loadAwal() {
        try {
            const res = await fetch('/api/stok/terkini');
            if (res.ok) updateTelemetri(await res.json());
        } catch (e) {}
        refreshAlarm();
        refreshBarang();
        loadGrafik();
    }

    connectSSE();
    loadAwal();
    setInterval(loadGrafik, 30000);
    setInterval(refreshAlarm, 60000);   // memperbarui waktu relatif
    setInterval(refreshBarang, 60000);
})();