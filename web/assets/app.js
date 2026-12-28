/* CMA Data Builder: the local interface.
 *
 * Every figure is worked out by the Go package behind /api. This file reads
 * the answers and draws them; it parses and computes nothing itself, so there
 * is no second copy of the arithmetic to drift out of step with the tested one.
 * Everything typed goes into the page with textContent, never as markup. */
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

  function api(method, path, body) {
    var options = { method: method, headers: { "Content-Type": "application/json" } };
    if (body !== undefined) options.body = JSON.stringify(body);
    return fetch(path, options).then(function (response) {
      return response.json().then(function (payload) {
        if (!response.ok) {
          var err = new Error((payload && payload.error) || ("the tool returned " + response.status));
          err.fields = payload && payload.fields;
          throw err;
        }
        return payload;
      });
    });
  }
  function fail(err) { flash(err && err.message ? err.message : String(err), "bad"); }

  var state = null;
  var report = null;
  var editing = null; // id of the year in the form, or null for a new one

  /* ---------- tabs ---------- */
  var tabs = Array.prototype.slice.call(document.querySelectorAll("[data-tab]"));
  function show(name) {
    tabs.forEach(function (b) {
      var on = b.getAttribute("data-tab") === name;
      b.setAttribute("aria-pressed", on ? "true" : "false");
      byId("panel-" + b.getAttribute("data-tab")).hidden = !on;
    });
    flash("");
  }
  tabs.forEach(function (b) { b.addEventListener("click", function () { show(b.getAttribute("data-tab")); }); });

  /* ---------- loading ---------- */
  function load() {
    return Promise.all([api("GET", "api/state"), api("GET", "api/report")]).then(function (both) {
      state = both[0];
      report = both[1];
      draw();
    }).catch(fail);
  }

  function draw() {
    byId("data-file").textContent = state.dataFile;
    byId("data-file-full").textContent = state.dataFile;
    byId("max-years").textContent = state.maxYears;
    if (document.activeElement !== byId("business")) byId("business").value = state.business || "";
    drawStatus();
    drawYears();
    drawTables();
    drawExport();
  }

  function drawStatus() {
    var line = byId("status-line");
    if (report.draft) {
      line.className = "status-line bad";
      line.textContent = "DRAFT: " + report.draftReasons.length + " blocking " + (report.draftReasons.length === 1 ? "problem" : "problems") +
        ". See Checks and export. Exports are stamped DRAFT until they are fixed.";
    } else {
      line.className = "status-line ok";
      line.textContent = "Every balance sheet balances and the parameters are confirmed. Read the warnings under Checks and export before you submit.";
    }
  }

  /* ---------- years ---------- */
  function drawYears() {
    var box = byId("year-list");
    clear(box);
    if (!state.years.length) {
      box.appendChild(el("p", "empty", "No years yet. Fill in the form below for your earliest audited year first, then add the rest."));
      return;
    }
    var grid = el("div", "years");
    state.years.forEach(function (y) {
      var card = el("div", "yearcard" + (editing === y.id ? " editing" : ""));
      card.appendChild(el("h4", null, y.label));
      var kind = state.kinds.filter(function (k) { return k.value === y.kind; })[0];
      card.appendChild(el("p", null, (kind ? kind.label : y.kind) + " · ends " + y.end + " · " + y.months + " months · " +
        Object.keys(y.values).length + " of " + state.inputs.length + " lines filled"));
      var acts = el("div", "acts");
      var edit = el("button", null, "Edit");
      edit.type = "button";
      edit.setAttribute("aria-label", "Edit " + y.label);
      edit.addEventListener("click", function () { fillForm(y); });
      var del = el("button", "danger", "Delete");
      del.type = "button";
      del.setAttribute("aria-label", "Delete " + y.label);
      del.addEventListener("click", function () {
        if (!window.confirm("Delete every figure for " + y.label + "? This cannot be undone.")) return;
        api("DELETE", "api/year?id=" + encodeURIComponent(y.id)).then(function () {
          if (editing === y.id) fillForm(null);
          flash(y.label + " deleted.", "ok");
          return load();
        }).catch(fail);
      });
      acts.appendChild(edit);
      acts.appendChild(del);
      card.appendChild(acts);
      grid.appendChild(card);
    });
    box.appendChild(grid);
  }

  var sectionTitles = { operating: "Operating statement (profit and loss)", liabilities: "Balance sheet: liabilities", assets: "Balance sheet: assets" };
  var builtFields = false;

  function buildFields() {
    if (builtFields) return;
    builtFields = true;
    var box = byId("fields");
    var section = null, group = null, grid = null;
    state.inputs.forEach(function (line) {
      if (line.section !== section) {
        section = line.section;
        box.appendChild(el("h3", "section-title", sectionTitles[section] || section));
        group = null;
      }
      if (line.group !== group) {
        group = line.group;
        var fs = el("fieldset", "group");
        fs.appendChild(el("legend", null, group));
        grid = el("div", "fieldgrid");
        fs.appendChild(grid);
        box.appendChild(fs);
      }
      var field = el("div", "field");
      field.setAttribute("data-key", line.key);
      var label = el("label", null, line.label + " ");
      label.htmlFor = "v-" + line.key;
      if (line.hint) label.appendChild(el("span", "hint", line.hint));
      var wrap = el("div", "inp has-pre");
      wrap.appendChild(el("span", "pre", "₹"));
      var input = el("input");
      input.type = "text";
      input.inputMode = "decimal";
      input.id = "v-" + line.key;
      input.placeholder = line.allowNegative ? "0 or -0" : "0";
      wrap.appendChild(input);
      field.appendChild(label);
      field.appendChild(wrap);
      grid.appendChild(field);
    });
  }

  function clearFieldErrors() {
    Array.prototype.forEach.call(document.querySelectorAll("#fields .field"), function (f) {
      f.classList.remove("bad");
      var e = f.querySelector(".err");
      if (e) e.remove();
      f.querySelector("input").removeAttribute("aria-invalid");
    });
  }

  function fillForm(y) {
    buildFields();
    clearFieldErrors();
    editing = y ? y.id : null;
    byId("year-form-title").textContent = y ? "Editing " + y.label : "New year";
    byId("y-label").value = y ? y.label : "";
    byId("y-end").value = y ? y.end : "";
    byId("y-kind").value = y ? y.kind : "audited";
    byId("y-months").value = y ? y.months : 12;
    state.inputs.forEach(function (line) {
      byId("v-" + line.key).value = y && y.values[line.key] ? y.values[line.key] : "";
    });
    drawYears();
    if (y) byId("y-label").focus();
  }

  byId("year-new").addEventListener("click", function () { fillForm(null); byId("y-label").focus(); });
  byId("year-cancel").addEventListener("click", function () { fillForm(null); });

  byId("year-form").addEventListener("submit", function (ev) {
    ev.preventDefault();
    clearFieldErrors();
    var values = {};
    state.inputs.forEach(function (line) { values[line.key] = byId("v-" + line.key).value; });
    var body = {
      id: editing || "", label: byId("y-label").value, end: byId("y-end").value,
      kind: byId("y-kind").value, months: parseInt(byId("y-months").value, 10) || 0, values: values
    };
    // After a save the form stays on that year, so typing the next year over it would replace it.
    var was = editing && state.years.filter(function (y) { return y.id === editing; })[0];
    if (was && (was.label !== body.label.trim() || was.end !== body.end) &&
        !window.confirm("This form is editing " + was.label + " (balance sheet " + was.end + "). Saving replaces it with " +
          (body.label.trim() || "a year with no label") + " (" + (body.end || "no date") + "), and " + was.label +
          "'s figures will be gone. To add another year instead, press Cancel, then Start a new year.")) return;
    api("POST", "api/year", body).then(function (res) {
      flash((body.label || "The year") + " saved. Every form has been worked out again.", "ok");
      editing = res.id;
      return load().then(function () {
        var saved = state.years.filter(function (y) { return y.id === res.id; })[0];
        if (saved) fillForm(saved);
      });
    }).catch(function (err) {
      fail(err);
      (err.fields || []).forEach(function (fe) {
        var f = document.querySelector('#fields .field[data-key="' + fe.key + '"]');
        if (!f) return;
        f.classList.add("bad");
        var input = f.querySelector("input");
        input.setAttribute("aria-invalid", "true");
        f.appendChild(el("span", "err", fe.message));
      });
      var first = document.querySelector("#fields .field.bad input");
      if (first) first.focus();
    });
  });

  byId("business-save").addEventListener("click", function () {
    api("PUT", "api/business", { business: byId("business").value }).then(function () {
      flash("Name saved.", "ok");
      return load();
    }).catch(fail);
  });

  /* ---------- forms ---------- */
  function drawTables() {
    Array.prototype.forEach.call(document.querySelectorAll("[data-table]"), function (holder) {
      var t = report.tables.filter(function (x) { return x.id === holder.getAttribute("data-table"); })[0];
      clear(holder);
      if (!t) return;
      var wrap = el("div", "formtable");
      wrap.appendChild(el("h2", null, (report.draft ? "DRAFT · " : "") + t.title));
      wrap.appendChild(el("p", "note", t.note));
      wrap.appendChild(el("p", "units", report.units + " " + report.notice));
      if (t.empty) {
        wrap.appendChild(el("p", "empty", t.empty));
        holder.appendChild(wrap);
        return;
      }
      var scroller = el("div", "tablewrap");
      scroller.tabIndex = 0;
      scroller.setAttribute("role", "region");
      scroller.setAttribute("aria-label", t.title);
      var table = el("table", "cma");
      var thead = el("thead"), hr = el("tr");
      hr.appendChild(el("th", null, "Line"));
      t.columns.forEach(function (c) {
        var th = el("th", null, c.label);
        th.scope = "col";
        th.appendChild(el("span", "colsub", c.sub));
        hr.appendChild(th);
      });
      thead.appendChild(hr);
      table.appendChild(thead);
      var tbody = el("tbody");
      t.rows.forEach(function (r) {
        var tr = el("tr", r.style);
        var th = el("th", null, r.label);
        th.scope = "row";
        tr.appendChild(th);
        r.cells.forEach(function (c, i) {
          var td = el("td", c.kind === "blank" ? "blank" : (c.kind === "na" ? "na" : ""));
          if (c.flag) td.classList.add(c.flag);
          td.setAttribute("data-label", t.columns[i].label);
          if (c.kind !== "blank") {
            var val = el("span", null, c.text);
            if (c.note) val.appendChild(el("span", "cellnote", c.note));
            td.appendChild(val);
          }
          tr.appendChild(td);
        });
        tbody.appendChild(tr);
      });
      table.appendChild(tbody);
      scroller.appendChild(table);
      wrap.appendChild(scroller);
      holder.appendChild(wrap);
    });
  }

  /* ---------- checks, parameters, export ---------- */
  function drawExport() {
    var v = byId("verdict");
    clear(v);
    if (report.draft) {
      v.className = "verdict draft";
      v.appendChild(el("p", "v", "DRAFT: not ready to submit"));
      v.appendChild(el("p", null, "The exports carry this stamp and these reasons until each is fixed:"));
      var ul = el("ul");
      report.draftReasons.forEach(function (r) { ul.appendChild(el("li", null, r)); });
      v.appendChild(ul);
    } else {
      v.className = "verdict clear";
      v.appendChild(el("p", "v", "No blocking problem found by this tool's checks"));
      v.appendChild(el("p", null, "That means every balance sheet balances and you confirmed the parameters on " + report.confirmedAt +
        ". It does not mean the figures are right or that a bank will sanction a limit. " + report.notice));
    }
    var list = byId("checks");
    clear(list);
    if (!report.checks.length) list.appendChild(el("li", null, "No warnings."));
    report.checks.forEach(function (c) {
      var li = el("li", c.level);
      li.appendChild(el("span", "lvl", c.level === "bad" ? "BLOCKING" : c.level === "warn" ? "CHECK" : "NOTE"));
      li.appendChild(document.createTextNode((c.year ? c.year + ": " : "") + c.text));
      list.appendChild(li);
    });

    if (!document.getElementById("params-form").contains(document.activeElement)) fillParams(state.params);
    var tbody = document.querySelector("#param-sources tbody");
    clear(tbody);
    report.params.forEach(function (p) {
      var tr = el("tr");
      tr.appendChild(el("td", null, p.label));
      tr.appendChild(el("td", null, p.value));
      tr.appendChild(el("td", null, p.source));
      tbody.appendChild(tr);
    });
    byId("confirm-state").textContent = state.confirmed
      ? "Confirmed by you on " + state.confirmedAt + " for exactly the set shown above."
      : "Not confirmed. Until you confirm the set shown above, every export is a DRAFT.";
    byId("confirm").disabled = state.confirmed;
  }

  function fillParams(p) {
    byId("p-tandon").value = p.tandonMargin;
    byId("p-cap").value = p.turnoverCap;
    byId("p-treq").value = p.turnoverRequirement;
    byId("p-tmargin").value = p.turnoverMargin;
    byId("p-export").checked = p.excludeExportReceivables;
    byId("p-quasi").checked = p.promoterLoansAsQuasiEquity;
    byId("p-cr").value = p.minCurrentRatio;
    byId("p-dscr").value = p.minDSCR;
    byId("p-tol").value = p.maxTOLTNW;
  }

  byId("params-form").addEventListener("submit", function (ev) {
    ev.preventDefault();
    api("PUT", "api/params", {
      tandonMargin: byId("p-tandon").value, turnoverCap: byId("p-cap").value,
      turnoverRequirement: byId("p-treq").value, turnoverMargin: byId("p-tmargin").value,
      excludeExportReceivables: byId("p-export").checked, promoterLoansAsQuasiEquity: byId("p-quasi").checked,
      minCurrentRatio: byId("p-cr").value, minDSCR: byId("p-dscr").value, maxTOLTNW: byId("p-tol").value
    }).then(function (res) {
      flash(res.confirmed ? "Parameters saved; unchanged, so still confirmed." : "Parameters saved. Confirm them below before you export.", "ok");
      document.activeElement.blur();
      return load();
    }).catch(fail);
  });
  byId("params-defaults").addEventListener("click", function () { fillParams(state.defaults); flash("Defaults filled in. Save them to use them."); });
  byId("confirm").addEventListener("click", function () {
    api("POST", "api/confirm", { fingerprint: state.fingerprint }).then(function () {
      flash("Parameters confirmed.", "ok");
      return load();
    }).catch(function (err) { fail(err); load(); });
  });

  /* ---------- start ---------- */
  api("GET", "api/state").then(function (s) {
    state = s;
    var kind = byId("y-kind");
    s.kinds.forEach(function (k) {
      var o = el("option", null, k.label);
      o.value = k.value;
      kind.appendChild(o);
    });
    buildFields();
    fillForm(null);
    return load();
  }).catch(fail);
})();
