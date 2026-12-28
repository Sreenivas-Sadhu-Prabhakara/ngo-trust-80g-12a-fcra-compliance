/* NGO / Trust 80G-12A & FCRA Compliance Suite — the local interface.
 *
 * Every rule lives in the Go package behind /api; this file asks for answers
 * and draws them. Everything typed by a person goes into the page with
 * textContent, never as markup. Money crosses the wire as integer paise. */
(function () {
  "use strict";

  function el(tag, className, text) {
    var node = document.createElement(tag);
    if (className) node.className = className;
    if (text !== undefined && text !== null) node.textContent = String(text);
    return node;
  }
  function clear(node) { while (node.firstChild) node.removeChild(node.firstChild); }
  function byId(id) { return document.getElementById(id); }
  function flash(message, level) {
    var box = byId("flash");
    box.textContent = message || "";
    if (level) box.setAttribute("data-level", level); else box.removeAttribute("data-level");
    box.hidden = !message;
  }
  function qs(params) {
    return "?" + Object.keys(params).filter(function (k) { return params[k] !== undefined && params[k] !== ""; })
      .map(function (k) { return encodeURIComponent(k) + "=" + encodeURIComponent(params[k]); }).join("&");
  }
  function api(method, path, body, contentType) {
    var options = { method: method, headers: {} };
    if (body !== undefined) {
      options.headers["Content-Type"] = contentType || "application/json";
      options.body = contentType ? body : JSON.stringify(body);
    }
    return fetch(path, options).then(function (response) {
      return response.json().then(function (payload) {
        if (!response.ok) throw new Error((payload && payload.error) || ("the tool returned " + response.status));
        return payload;
      });
    });
  }
  function fail(err) { flash(err.message || String(err), "bad"); }

  /* ---------- money: integer paise, never a float ---------- */
  function toPaise(text) {
    var clean = String(text || "").replace(/[,\s₹]/g, "");
    if (!/^\d{0,13}(\.\d{1,2})?$/.test(clean) || clean === "" || clean === ".") throw new Error("“" + text + "” is not an amount in rupees");
    var parts = clean.split(".");
    var frac = ((parts[1] || "") + "00").slice(0, 2);
    return Number(parts[0] || "0") * 100 + Number(frac);
  }
  function inr(paise) {
    var neg = paise < 0, p = Math.abs(paise);
    var whole = String(Math.floor(p / 100)), frac = String(p % 100).padStart(2, "0");
    var last3 = whole.slice(-3), rest = whole.slice(0, -3);
    if (rest) last3 = rest.replace(/\B(?=(\d{2})+(?!\d))/g, ",") + "," + last3;
    return (neg ? "−₹" : "₹") + last3 + (frac === "00" ? "" : "." + frac);
  }
  function plainRupees(paise) { return paise ? (paise % 100 ? (paise / 100).toFixed(2) : String(paise / 100)) : ""; }

  /* ---------- financial years ---------- */
  function fyOf(dateText) {
    var y = Number(dateText.slice(0, 4)), m = Number(dateText.slice(5, 7));
    return m >= 4 ? y : y - 1;
  }
  function fyName(y) { return y + "-" + String((y + 1) % 100).padStart(2, "0"); }

  /* ---------- state ---------- */
  var S = { state: null, entity: null, tab: "calendar" };
  function entityId() { return byId("entity").value; }
  function asOf() { return byId("asof").value || S.state.today; }
  function fy() { return byId("fy").value; }

  function loadState(selectId) {
    return api("GET", "/api/state").then(function (state) {
      S.state = state;
      byId("data-file").textContent = state.dataFile;
      if (!byId("asof").value) byId("asof").value = state.today;
      fillFYs();
      var sel = byId("entity"); clear(sel);
      state.entities.forEach(function (e) { var o = el("option", null, e.name); o.value = e.id; sel.appendChild(o); });
      if (selectId) sel.value = selectId;
      byId("no-entity").hidden = state.entities.length > 0;
      fillChoices();
      return loadEntity();
    });
  }
  function fillFYs() {
    var sel = byId("fy"), keep = sel.value, now = fyOf(asOf());
    clear(sel);
    for (var y = now; y >= now - 6; y--) { var o = el("option", null, "FY " + fyName(y)); o.value = fyName(y); sel.appendChild(o); }
    sel.value = keep || fyName(now - 1);
  }
  function fillChoices() {
    function fill(id, list, offset) {
      var sel = byId(id); clear(sel);
      list.forEach(function (label, i) { if (!label) return; var o = el("option", null, offset ? i + " – " + label : label); o.value = offset ? String(i) : label; sel.appendChild(o); });
    }
    fill("d-code", S.state.idCodes, true);
    var none = el("option", null, "Not recorded"); none.value = "0"; byId("d-code").insertBefore(none, byId("d-code").firstChild);
    fill("g-type", S.state.donationTypes); fill("g-mode", S.state.modes); fill("g-section", S.state.sections);
    byId("import-cols").textContent = S.state.importColumns.join(",");
  }
  function loadEntity() {
    if (!entityId()) { S.entity = null; return render(); }
    return api("GET", "/api/entity" + qs({ entity: entityId() })).then(function (e) { S.entity = e; return render(); });
  }

  /* ---------- tabs ---------- */
  document.querySelectorAll("[data-tab]").forEach(function (b) {
    b.addEventListener("click", function () {
      S.tab = b.getAttribute("data-tab");
      document.querySelectorAll("[data-tab]").forEach(function (x) { x.setAttribute("aria-pressed", String(x === b)); });
      document.querySelectorAll(".panel").forEach(function (p) { p.hidden = p.id !== "panel-" + S.tab; });
      flash("");
      render().catch(fail);
    });
  });

  function render() {
    var needsEntity = S.tab !== "profile" && S.tab !== "settings";
    if (needsEntity && !S.entity) { document.querySelectorAll(".panel").forEach(function (p) { if (p.id === "panel-" + S.tab) p.hidden = true; }); return Promise.resolve(); }
    byId("panel-" + S.tab).hidden = false;
    return ({ calendar: renderCalendar, profile: renderProfile, donors: renderDonors, bd: renderBD, be: renderBE,
      fcra: renderFCRA, checklists: renderChecklists, settings: renderSettings })[S.tab]();
  }

  /* ---------- calendar ---------- */
  var STATUS = { "filed": ["green", "Filed"], "overdue": ["red", "Overdue"], "lapsed": ["red", "Lapsed"], "action-needed": ["red", "Action needed"], "due-soon": ["amber", "Due soon"], "upcoming": ["", "Upcoming"] };
  function renderCalendar() {
    return api("GET", "/api/calendar" + qs({ entity: entityId(), asOf: asOf(), from: byId("cal-from").value, to: byId("cal-to").value })).then(function (cal) {
      byId("cal-from").value = cal.from; byId("cal-to").value = cal.to;
      var counts = byId("cal-counts"); clear(counts);
      [["red", cal.counts.overdue, "Overdue or action needed"], ["amber", cal.counts.dueSoon, "Due soon"], ["", cal.counts.upcoming, "Upcoming"], ["green", cal.counts.filed, "Filed"]].forEach(function (c) {
        var box = el("div", "c " + c[0]); box.appendChild(el("div", "n", c[1])); box.appendChild(el("div", "l", c[2])); counts.appendChild(box);
      });
      var body = byId("cal-table").tBodies[0]; clear(body);
      if (!cal.items.length) { var tr = body.insertRow(); var td = tr.insertCell(); td.colSpan = 7; td.textContent = "Nothing due in this window."; }
      cal.items.forEach(function (it) {
        var tr = body.insertRow(), st = STATUS[it.status] || ["", it.status];
        tr.insertCell().appendChild(el("span", "chip " + st[0], st[1]));
        tr.insertCell().textContent = it.due || "—";
        var days = tr.insertCell(); days.className = "num"; days.textContent = it.due ? it.daysLeft : "";
        var what = tr.insertCell(); what.appendChild(el("strong", null, it.form)); what.appendChild(el("div", null, it.title));
        if (it.note) what.appendChild(el("div", "small", it.note));
        tr.insertCell().textContent = it.period;
        var basis = tr.insertCell(); basis.appendChild(el("div", "small", it.basis));
        if (!it.confirmed) basis.appendChild(el("span", "basis convention", "check current rules"));
        var filed = tr.insertCell();
        if (it.id === "csr1") { filed.textContent = it.filing ? it.filing.ack : "Record the number under Entity"; return; }
        if (it.filing) {
          filed.appendChild(el("div", null, it.filing.filedOn)); if (it.filing.ack) filed.appendChild(el("div", "small", it.filing.ack));
          var undo = el("button", null, "Undo"); undo.type = "button"; undo.addEventListener("click", function () { saveFiling(it.key, "", ""); }); filed.appendChild(undo);
        } else {
          var rec = el("button", null, "Record filing"); rec.type = "button";
          rec.addEventListener("click", function () {
            var on = window.prompt("Filed on (YYYY-MM-DD)", S.state.today); if (!on) return;
            var ack = window.prompt("Acknowledgement / ARN / SRN", "") || "";
            saveFiling(it.key, on, ack);
          });
          filed.appendChild(rec);
        }
      });
    });
  }
  function saveFiling(key, on, ack) {
    api("PUT", "/api/filing" + qs({ entity: entityId() }), { key: key, filedOn: on, ack: ack })
      .then(loadEntity).then(function () { flash(on ? "Filing recorded." : "Filing cleared.", "ok"); }).catch(fail);
  }
  byId("cal-from").addEventListener("change", function () { renderCalendar().catch(fail); });
  byId("cal-to").addEventListener("change", function () { renderCalendar().catch(fail); });
  byId("cal-print").addEventListener("click", function () { window.print(); });

  /* ---------- entity profile ---------- */
  var REGS = [["reg12AB", "Section 12AB registration", true], ["reg80G", "Section 80G approval", true], ["fcra", "FCRA registration certificate", false]];
  (function buildRegs() {
    var grid = el("div", "reggrid");
    REGS.forEach(function (r) {
      var fs = el("fieldset"); fs.appendChild(el("legend", null, r[1]));
      function field(key, label, type) {
        var f = el("div", "field"), id = "r-" + r[0] + "-" + key;
        if (type === "checkbox") {
          var l = el("label", "check"); var cb = el("input"); cb.type = "checkbox"; cb.id = id; l.appendChild(cb); l.appendChild(document.createTextNode(" " + label)); f.appendChild(l);
        } else {
          var lab = el("label", null, label); lab.htmlFor = id; f.appendChild(lab); var inp = el("input"); inp.type = type; inp.id = id; f.appendChild(inp);
        }
        fs.appendChild(f);
      }
      field("number", r[0] === "fcra" ? "Registration number" : "Registration number (URN)", "text");
      field("validFrom", "Valid from", "date"); field("validTo", "Valid to", "date");
      if (r[2]) { field("provisional", "Provisional registration", "checkbox"); field("commencedOn", "Activities started on (provisional only)", "date"); }
      grid.appendChild(fs);
    });
    byId("p-regs").appendChild(grid);
  })();

  function renderProfile() {
    var e = S.entity || { kind: "trust", reg12AB: {}, reg80G: {}, fcra: {}, csr: {} };
    byId("p-name").value = e.name || ""; byId("p-kind").value = e.kind || "trust";
    byId("p-pan").value = e.pan || ""; byId("p-address").value = e.address || "";
    byId("p-audit").checked = !!e.auditRequired; byId("p-business").checked = !!e.businessIncome;
    REGS.forEach(function (r) {
      var reg = e[r[0]] || {};
      ["number", "validFrom", "validTo", "commencedOn"].forEach(function (k) { var x = byId("r-" + r[0] + "-" + k); if (x) x.value = reg[k] || ""; });
      var p = byId("r-" + r[0] + "-provisional"); if (p) p.checked = !!reg.provisional;
    });
    byId("p-csr-wanted").checked = !!(e.csr && e.csr.wanted); byId("p-csr-number").value = (e.csr && e.csr.number) || ""; byId("p-csr-date").value = (e.csr && e.csr.registeredOn) || "";
    byId("p-delete").disabled = !S.entity;
    return Promise.resolve();
  }
  byId("profile-form").addEventListener("submit", function (ev) {
    ev.preventDefault();
    var body = { id: S.entity ? S.entity.id : "", name: byId("p-name").value, kind: byId("p-kind").value, pan: byId("p-pan").value,
      address: byId("p-address").value, auditRequired: byId("p-audit").checked, businessIncome: byId("p-business").checked,
      csr: { wanted: byId("p-csr-wanted").checked, number: byId("p-csr-number").value.trim(), registeredOn: byId("p-csr-date").value } };
    REGS.forEach(function (r) {
      var reg = {};
      ["number", "validFrom", "validTo", "commencedOn"].forEach(function (k) { var x = byId("r-" + r[0] + "-" + k); if (x) reg[k] = k === "number" ? x.value.trim() : x.value; });
      var p = byId("r-" + r[0] + "-provisional"); if (p) reg.provisional = p.checked;
      body[r[0]] = reg;
    });
    api("PUT", "/api/entity", body).then(function (saved) { return loadState(saved.id); })
      .then(function () { flash("Entity saved.", "ok"); }).catch(fail);
  });
  byId("p-new").addEventListener("click", function () { S.entity = null; renderProfile(); byId("p-name").focus(); });
  byId("p-delete").addEventListener("click", function () {
    if (!S.entity || !window.confirm("Delete " + S.entity.name + " and every donor, donation and filing recorded for it?")) return;
    api("DELETE", "/api/entity" + qs({ id: S.entity.id })).then(function () { return loadState(); }).then(function () { flash("Entity deleted.", "ok"); }).catch(fail);
  });

  /* ---------- donors and donations ---------- */
  function donorName(id) { var d = S.entity.donors.filter(function (x) { return x.id === id; })[0]; return d ? d.name : "?"; }
  function renderDonors() {
    var e = S.entity, year = fy(), givenThisYear = {};
    e.donations.forEach(function (g) { if (fyName(fyOf(g.date)) === year) givenThisYear[g.donorId] = (givenThisYear[g.donorId] || 0) + g.amount; });
    var body = byId("donor-table").tBodies[0]; clear(body);
    var sorted = e.donors.slice().sort(function (a, b) { return a.name.localeCompare(b.name); });
    var sel = byId("g-donor"), keep = sel.value; clear(sel);
    sorted.forEach(function (d) {
      var o = el("option", null, d.name + (d.idNumber ? " · " + d.idNumber : "")); o.value = d.id; sel.appendChild(o);
      var tr = body.insertRow();
      tr.insertCell().textContent = d.name;
      tr.insertCell().textContent = d.idCode ? (S.state.idCodes[d.idCode].split(" ")[0] + " " + d.idNumber) : "none";
      tr.insertCell().textContent = d.address;
      var amt = tr.insertCell(); amt.className = "num"; amt.textContent = givenThisYear[d.id] ? inr(givenThisYear[d.id]) : "";
      var act = tr.insertCell();
      var edit = el("button", null, "Edit"); edit.type = "button"; act.appendChild(edit);
      edit.addEventListener("click", function () { byId("d-id").value = d.id; byId("d-name").value = d.name; byId("d-code").value = String(d.idCode); byId("d-number").value = d.idNumber; byId("d-address").value = d.address; byId("d-name").focus(); });
      var del = el("button", null, "Delete"); del.type = "button"; act.appendChild(del);
      del.addEventListener("click", function () { if (window.confirm("Delete donor " + d.name + "?")) mutate("DELETE", "/api/donor", { id: d.id }, "Donor deleted."); });
    });
    if (keep) sel.value = keep;

    var gifts = byId("gift-table").tBodies[0]; clear(gifts);
    e.donations.filter(function (g) { return fyName(fyOf(g.date)) === year; }).sort(function (a, b) { return a.date < b.date ? 1 : -1; }).forEach(function (g) {
      var tr = gifts.insertRow();
      tr.insertCell().textContent = g.date; tr.insertCell().textContent = donorName(g.donorId);
      tr.insertCell().textContent = g.type + (g.foreign ? " · FC" : ""); tr.insertCell().textContent = g.mode.split(" ")[0];
      tr.insertCell().textContent = g.receipt;
      var amt = tr.insertCell(); amt.className = "num"; amt.textContent = inr(g.amount);
      var act = tr.insertCell();
      var edit = el("button", null, "Edit"); edit.type = "button"; act.appendChild(edit);
      edit.addEventListener("click", function () {
        byId("g-id").value = g.id; byId("g-donor").value = g.donorId; byId("g-date").value = g.date; byId("g-amount").value = plainRupees(g.amount);
        byId("g-type").value = g.type; byId("g-mode").value = g.mode; byId("g-section").value = g.section; byId("g-receipt").value = g.receipt; byId("g-foreign").checked = g.foreign;
      });
      var del = el("button", null, "Delete"); del.type = "button"; act.appendChild(del);
      del.addEventListener("click", function () { if (window.confirm("Delete this donation?")) mutate("DELETE", "/api/donation", { id: g.id }, "Donation deleted."); });
    });
    if (!gifts.rows.length) { var tr = gifts.insertRow(); var td = tr.insertCell(); td.colSpan = 7; td.textContent = "No donations recorded in FY " + year + "."; }
    return Promise.resolve();
  }
  function mutate(method, path, params, done, body, ct) {
    params.entity = entityId();
    return api(method, path + qs(params), body, ct).then(function (out) { return loadEntity().then(function () { flash(done, "ok"); return out; }); }).catch(fail);
  }
  byId("donor-form").addEventListener("submit", function (ev) {
    ev.preventDefault();
    mutate("PUT", "/api/donor", {}, "Donor saved.", { id: byId("d-id").value, name: byId("d-name").value, idCode: Number(byId("d-code").value),
      idNumber: byId("d-number").value, address: byId("d-address").value }).then(function (out) { if (out) byId("donor-form").reset(); });
  });
  byId("donor-form").addEventListener("reset", function () { byId("d-id").value = ""; });
  byId("gift-form").addEventListener("submit", function (ev) {
    ev.preventDefault();
    var amount; try { amount = toPaise(byId("g-amount").value); } catch (err) { return fail(err); }
    mutate("PUT", "/api/donation", {}, "Donation saved.", { id: byId("g-id").value, donorId: byId("g-donor").value, date: byId("g-date").value, amount: amount,
      type: byId("g-type").value, mode: byId("g-mode").value, section: byId("g-section").value, receipt: byId("g-receipt").value, foreign: byId("g-foreign").checked })
      .then(function (out) { if (out) { byId("g-id").value = ""; byId("g-amount").value = ""; byId("g-receipt").value = ""; } });
  });
  byId("gift-form").addEventListener("reset", function () { byId("g-id").value = ""; });
  byId("import-file").addEventListener("change", function () {
    var file = byId("import-file").files[0]; if (!file) return;
    file.text().then(function (text) {
      return api("POST", "/api/donations.csv" + qs({ entity: entityId() }), text, "text/csv");
    }).then(function (res) {
      return loadEntity().then(function () {
        flash("Imported " + res.added + " donation(s), " + res.newDonors + " new donor(s)." + (res.warnings.length ? " Skipped: " + res.warnings.join(" · ") : ""), res.warnings.length ? "bad" : "ok");
      });
    }).catch(fail).then(function () { byId("import-file").value = ""; });
  });

  /* ---------- Form 10BD ---------- */
  function renderBD() {
    var params = { entity: entityId(), fy: fy(), asOf: asOf() };
    return api("GET", "/api/10bd" + qs(params)).then(function (st) {
      byId("bd-title").textContent = st.form + " — statement of donations";
      var sum = byId("bd-summary"); clear(sum);
      var box = el("div", "result-primary");
      box.appendChild(el("div", "k", st.form + " · FY " + st.fy + " · " + st.rows.length + " row(s) · due " + st.due));
      box.appendChild(el("div", "v", inr(st.total)));
      box.appendChild(el("div", "sub", st.filing ? "Filed " + st.filing.filedOn + (st.filing.ack ? " · " + st.filing.ack : "") + (st.daysLate ? " · " + st.daysLate + " day(s) late, " + st.lateFeeName + " " + inr(st.lateFee) : " · on time")
        : (st.daysLate ? st.daysLate + " day(s) late as of " + asOf() + " · " + st.lateFeeName + " so far " + inr(st.lateFee) : "Not yet recorded as filed — record it on the calendar.")));
      sum.appendChild(box);
      var issues = byId("bd-issues"); clear(issues);
      st.issues.forEach(function (is) { issues.appendChild(el("li", is.level, (is.level === "error" ? "Error: " : "Check: ") + is.message)); });
      var dl = byId("bd-download");
      dl.href = "/api/10bd.csv" + qs(params);
      dl.setAttribute("aria-disabled", String(st.errors > 0 || !st.rows.length));
      var body = byId("bd-table").tBodies[0]; clear(body);
      st.rows.forEach(function (r) {
        var tr = body.insertRow();
        [r.sr, r.idCode, r.idNumber, r.section, r.name, r.address, r.type, r.mode].forEach(function (v, i) { var c = tr.insertCell(); c.textContent = v; if (i === 0) c.className = "num"; });
        var a = tr.insertCell(); a.className = "num"; a.textContent = inr(r.amount);
      });
    });
  }

  /* ---------- Form 10BE ---------- */
  function renderBE() {
    return api("GET", "/api/10be" + qs({ entity: entityId(), fy: fy(), asOf: asOf() })).then(function (set) {
      byId("be-title").textContent = set.form + " — certificate of donation, per donor";
      var status = byId("be-status"); clear(status);
      if (set.ready) status.appendChild(el("p", "chip green", set.certificates.length + " certificate(s) ready for FY " + set.fy));
      else { var ul = el("ul", "issues"); set.blocked.forEach(function (b) { ul.appendChild(el("li", "error", b)); }); status.appendChild(ul); }
      var list = byId("be-list"); clear(list);
      set.certificates.forEach(function (c) {
        var card = el("article", "cert");
        card.appendChild(el("h3", null, "Certificate of donation — " + set.form + " particulars"));
        card.appendChild(el("div", "small", c.number + (set.ready ? "" : " · DRAFT — not ready to issue")));
        var dl = el("dl");
        [["Name of the entity", c.entityName], ["PAN of the entity", c.entityPan], ["Address", c.entityAddress], ["Section 80G approval number", c.approval80G],
         [set.statementForm + " acknowledgement", c.arn || "not recorded"], [set.statementForm + " filed on", c.arnDate || "—"], ["Financial year", "FY " + c.fy],
         ["Name of donor", c.donor.name], ["Address of donor", c.donor.address], ["Donor identification", (S.state.idCodes[c.donor.idCode] || "none") + " " + (c.donor.idNumber || "")]]
          .forEach(function (p) { dl.appendChild(el("dt", null, p[0])); dl.appendChild(el("dd", null, p[1])); });
        card.appendChild(dl);
        var t = el("table", "breakdown"), head = t.createTHead().insertRow();
        ["Section", "Donation type", "Mode of receipt", "Amount"].forEach(function (h, i) { var th = el("th", i === 3 ? "num" : null, h); head.appendChild(th); });
        var tb = t.createTBody();
        c.rows.forEach(function (r) { var tr = tb.insertRow(); [r.section, r.type, r.mode].forEach(function (v) { tr.insertCell().textContent = v; }); var a = tr.insertCell(); a.className = "num"; a.textContent = inr(r.amount); });
        var tot = tb.insertRow(); tot.className = "total"; tot.insertCell().textContent = "Total"; tot.insertCell(); tot.insertCell(); var a = tot.insertCell(); a.className = "num"; a.textContent = inr(c.total);
        card.appendChild(t);
        list.appendChild(card);
      });
    });
  }
  byId("be-print").addEventListener("click", function () { window.print(); });

  /* ---------- FCRA ---------- */
  function renderFCRA() {
    return api("GET", "/api/fcra" + qs({ entity: entityId(), fy: fy() })).then(function (s) {
      var out = byId("fcra-result"); clear(out);
      if (!S.entity.fcra || !S.entity.fcra.number) out.appendChild(el("p", "small", "No FCRA registration is recorded for this entity; FC-4 and the renewal are left off the calendar."));
      var box = el("div", "result-primary");
      box.appendChild(el("div", "k", "FY " + s.fy + " · administrative expenses against the " + s.capPercent + "% cap"));
      box.appendChild(el("div", "v", s.received ? (s.adminShareBasisPoints / 100).toFixed(2) + "%" : "—"));
      box.appendChild(el("div", "sub", "Received " + inr(s.received) + " (" + s.recordedCount + " foreign donation(s) recorded, " + inr(s.recordedReceipts) + ") · admin " + inr(s.admin) + " · cap " + inr(s.cap)));
      out.appendChild(box);
      if (s.received) out.appendChild(el("p", "chip " + (s.within ? "green" : "red"), s.within ? "Within the cap, " + inr(s.headroom) + " to spare" : "Over the cap by " + inr(-s.headroom)));
      var entered = (S.entity.fcraYears || {})[s.fy] || {};
      byId("f-received").value = plainRupees(entered.received || 0); byId("f-admin").value = plainRupees(entered.admin || 0);
      byId("f-utilised").value = entered.utilised === undefined || entered.utilised === null ? "" : (plainRupees(entered.utilised) || "0");
    });
  }
  byId("fcra-form").addEventListener("submit", function (ev) {
    ev.preventDefault();
    var rec, adm, used;
    try {
      rec = byId("f-received").value.trim() ? toPaise(byId("f-received").value) : 0; adm = byId("f-admin").value.trim() ? toPaise(byId("f-admin").value) : 0;
      used = byId("f-utilised").value.trim() ? toPaise(byId("f-utilised").value) : null; // blank is "not entered", not nil
    } catch (err) { return fail(err); }
    mutate("PUT", "/api/fcra", {}, "Saved.", { fy: fy(), received: rec, admin: adm, utilised: used });
  });

  /* ---------- checklists ---------- */
  function renderChecklists() {
    var period = "FY " + fy();
    return api("GET", "/api/checklists" + qs({ entity: entityId(), period: period })).then(function (views) {
      var box = byId("checklists"); clear(box);
      views.forEach(function (v) {
        var card = el("div", "checklist");
        card.appendChild(el("h3", null, v.title + " — " + v.count + "/" + v.items.length));
        card.appendChild(el("div", "small", v.basis + " · " + period));
        var ul = el("ul");
        v.items.forEach(function (it) {
          var li = el("li"), l = el("label", "check"), cb = el("input"); cb.type = "checkbox"; cb.checked = !!v.done[it.id];
          cb.addEventListener("change", function () {
            api("PUT", "/api/tick" + qs({ entity: entityId() }), { key: v.id + "|" + period + "|" + it.id, done: cb.checked }).then(renderChecklists).catch(fail);
          });
          l.appendChild(cb); l.appendChild(document.createTextNode(" " + it.text)); li.appendChild(l); ul.appendChild(li);
        });
        card.appendChild(ul); box.appendChild(card);
      });
    });
  }

  /* ---------- settings ---------- */
  var PARAMS = [
    ["due10BD", "md", "Donation statement and certificates due (10BD/10BE; 113/114)", "Rule 18AB, 1962 Rules; rule 190(6), (8), 2026 Rules"],
    ["dueITR7", "md", "ITR-7 due: companies and audited entities", "Explanation 2 to s.139(1); s.263(1)(c), 2025 Act"],
    ["dueITR7NoAuditBusiness", "md", "ITR-7 due: not audited, business income (from FY 2025-26)", "Finance Act 2026"],
    ["dueITR7NoAudit", "md", "ITR-7 due: not audited, other", "check current rules"],
    ["dueAudit", "md", "Audit report due", "check current rules"],
    ["dueFC4", "md", "FC-4 due", "Rule 17, FCRA Rules 2011"],
    ["renewalLeadMonths", "int", "12AB / 80G renewal: months before expiry", "Section 12A(1)(ac), Section 80G(5)"],
    ["provisionalCommenceMonths", "int", "Provisional conversion: months after activities start", "Section 12A(1)(ac)"],
    ["fcraRenewalWindowMonths", "int", "FCRA renewal window opens, months before expiry", "Section 16(1), FCRA 2010"],
    ["fcraRenewalLeadMonths", "int", "FCRA renewal: last safe month before expiry", "check current rules"],
    ["fcraAdminCapPercent", "int", "FCRA administrative cap, per cent", "Section 8(1)(b), FCRA 2010"],
    ["fcraRenewalMinUtilised", "money", "FCRA renewal: minimum utilised over two years", "FCRA Amendment Rules 2026, from 22 June 2026"],
    ["lateFeePerDay", "money", "Donation statement late fee per day", "Section 234G of the 1961 Act — check current rules"],
    ["cashLimit", "money", "Cash donation limit for an 80G deduction", "Section 80G(5D)"],
    ["dueSoonDays", "int", "Amber when due within, days", "this tool's convention"]
  ];
  function renderSettings() {
    var box = byId("params-fields"); clear(box);
    var p = S.state.params, grid = el("div", "row3");
    PARAMS.forEach(function (def) {
      var f = el("div", "field"), lab = el("label", null, def[2] + " "); lab.appendChild(el("span", "hint", def[3])); lab.htmlFor = "pm-" + def[0]; f.appendChild(lab);
      var inp = el("input"); inp.type = "text"; inp.id = "pm-" + def[0];
      inp.value = def[1] === "md" ? String(p[def[0]].day).padStart(2, "0") + "/" + String(p[def[0]].month).padStart(2, "0") : def[1] === "money" ? plainRupees(p[def[0]]) || "0" : String(p[def[0]]);
      if (def[1] === "md") inp.placeholder = "DD/MM";
      f.appendChild(inp); grid.appendChild(f);
    });
    box.appendChild(grid);
    // Until this update one saved ITR-7 date reached every entity; it now reaches only companies and audited entities.
    var mine = p.dueITR7, def = S.state.defaults.dueITR7;
    if (mine.day !== def.day || mine.month !== def.month) {
      var warn = el("div", "note");
      warn.appendChild(el("p", null, "Your saved ITR-7 date, " + String(mine.day).padStart(2, "0") + "/" + String(mine.month).padStart(2, "0") +
        ", was used for every entity until the update of 28 December 2026. It now applies only to companies and entities that must be audited, whose date in the Finance Act 2026 table is 31/10. Unaudited entities use the two new dates below."));
      var take = el("button", "btn ghost", "Use 31/10 for companies and audited entities"); take.type = "button";
      take.addEventListener("click", function () { byId("pm-dueITR7").value = "31/10"; byId("params-form").requestSubmit(); });
      warn.appendChild(take); box.appendChild(warn);
    }
    return Promise.resolve();
  }
  byId("params-form").addEventListener("submit", function (ev) {
    ev.preventDefault();
    var out = {};
    try {
      PARAMS.forEach(function (def) {
        var v = byId("pm-" + def[0]).value.trim();
        if (def[1] === "md") { var m = /^(\d{1,2})\/(\d{1,2})$/.exec(v); if (!m) throw new Error(def[2] + ": use DD/MM"); out[def[0]] = { day: Number(m[1]), month: Number(m[2]) }; }
        else if (def[1] === "money") out[def[0]] = toPaise(v);
        else { if (!/^\d+$/.test(v)) throw new Error(def[2] + ": a whole number"); out[def[0]] = Number(v); }
      });
    } catch (err) { return fail(err); }
    api("PUT", "/api/params", out).then(function () { return loadState(entityId()); }).then(function () { flash("Dates and rates saved.", "ok"); }).catch(fail);
  });
  byId("params-reset").addEventListener("click", function () { S.state.params = S.state.defaults; renderSettings(); flash("Defaults restored — press Save to keep them."); });

  /* ---------- top-line controls ---------- */
  byId("entity").addEventListener("change", function () { flash(""); loadEntity().catch(fail); });
  byId("asof").addEventListener("change", function () { fillFYs(); byId("cal-from").value = ""; byId("cal-to").value = ""; render().catch(fail); });
  byId("fy").addEventListener("change", function () { render().catch(fail); });

  loadState().catch(fail);
})();
