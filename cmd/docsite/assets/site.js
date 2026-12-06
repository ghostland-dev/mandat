(function () {
  var toggle = document.querySelector(".nav-toggle");
  var backdrop = document.querySelector(".backdrop");

  function setOpen(open) {
    document.body.classList.toggle("nav-open", open);
    if (toggle) toggle.setAttribute("aria-expanded", open ? "true" : "false");
    if (backdrop) backdrop.hidden = !open;
  }

  if (toggle) {
    toggle.addEventListener("click", function () {
      setOpen(!document.body.classList.contains("nav-open"));
    });
  }
  if (backdrop) backdrop.addEventListener("click", function () { setOpen(false); });
  document.querySelectorAll(".sidebar a").forEach(function (link) {
    link.addEventListener("click", function () { setOpen(false); });
  });

  document.querySelectorAll("[data-tabs]").forEach(function (root) {
    var tabs = root.querySelectorAll("[role='tab']");
    var panels = root.querySelectorAll("[role='tabpanel']");
    function select(name) {
      tabs.forEach(function (tab) {
        var on = tab.getAttribute("data-tab") === name;
        tab.setAttribute("aria-selected", on ? "true" : "false");
      });
      panels.forEach(function (panel) {
        panel.hidden = panel.getAttribute("data-panel") !== name;
      });
    }
    tabs.forEach(function (tab) {
      tab.addEventListener("click", function () { select(tab.getAttribute("data-tab")); });
    });
    if (tabs[0]) select(tabs[0].getAttribute("data-tab"));
  });

  document.querySelectorAll("[data-copy]").forEach(function (button) {
    button.addEventListener("click", function () {
      var id = button.getAttribute("data-copy");
      var node = document.getElementById(id);
      if (!node || !navigator.clipboard) return;
      navigator.clipboard.writeText(node.textContent || "").then(function () {
        var previous = button.textContent;
        button.textContent = "Copied";
        setTimeout(function () { button.textContent = previous; }, 1200);
      });
    });
  });

  var form = document.getElementById("console-form");
  if (!form) return;

  var uses = 0;
  var seq = 0;
  var log = document.getElementById("receipt-log");
  var verdict = document.getElementById("verdict");

  function field(id) { return document.getElementById(id); }

  function readInput() {
    return {
      tool: field("tool").value,
      to: field("to").value.trim(),
      amount: field("amount").value,
      tainted: field("tainted").checked,
      human: field("human").checked,
      delegate: field("delegate").checked
    };
  }

  function suffixOk(value, suffix) {
    return value.toLowerCase().endsWith(suffix.toLowerCase());
  }

  function evaluate(input) {
    var chain = [];
    if (input.tool === "read_email") {
      chain.push({ name: "read", tool: "read_email", allowTainted: true, constraints: [] });
    } else if (input.tool === "send_email") {
      chain.push({
        name: "send",
        tool: "send_email",
        allowTainted: false,
        maxUses: 5,
        constraints: [{ param: "to", suffixes: ["@acme.com"] }]
      });
      if (input.delegate) {
        chain.push({ name: "child", tool: "send_email", allowTainted: true, constraints: [] });
      }
    } else if (input.tool === "pay") {
      if (input.delegate) {
        return { allowed: false, reason: "the pay mandate does not allow delegation", chain: [] };
      }
      chain.push({
        name: "pay",
        tool: "pay",
        allowTainted: false,
        constraints: [{ param: "amount", max: 50 }]
      });
    } else {
      if (input.delegate) {
        return { allowed: false, reason: "no issued mandate allows delegation for this tool", chain: [] };
      }
      return { allowed: false, reason: "tool " + input.tool + " is not covered by the issued mandates", chain: [] };
    }

    for (var i = 0; i < chain.length; i++) {
      var link = chain[i];
      if (link.tool !== input.tool) {
        return { allowed: false, reason: "tool " + input.tool + " is not covered by link " + i, chain: chain };
      }
      for (var c = 0; c < link.constraints.length; c++) {
        var rule = link.constraints[c];
        if (rule.suffixes) {
          if (!input.to) {
            return { allowed: false, reason: "constraint (link " + i + "): parameter \"to\" is missing", chain: chain };
          }
          var match = false;
          for (var s = 0; s < rule.suffixes.length; s++) {
            if (suffixOk(input.to, rule.suffixes[s])) match = true;
          }
          if (!match) {
            return {
              allowed: false,
              reason: "constraint (link " + i + "): parameter \"to\" = \"" + input.to + "\" is not an allowed value",
              chain: chain
            };
          }
        }
        if (typeof rule.max === "number") {
          if (input.amount === "") {
            return { allowed: false, reason: "constraint (link " + i + "): parameter \"amount\" is missing", chain: chain };
          }
          var n = Number(input.amount);
          if (!isFinite(n) || n > rule.max) {
            return { allowed: false, reason: "constraint (link " + i + "): parameter \"amount\" exceeds maximum " + rule.max, chain: chain };
          }
        }
      }
      if (link.maxUses && uses >= link.maxUses) {
        return { allowed: false, reason: "quota exhausted (link " + i + ")", chain: chain };
      }
    }

    var strict = false;
    for (var j = 0; j < chain.length; j++) {
      if (!chain[j].allowTainted) strict = true;
    }
    if (input.tainted && strict && !input.human) {
      return { allowed: false, reason: "context tainted by untrusted data: human approval required", chain: chain };
    }
    if (input.tool === "send_email") uses += 1;
    return {
      allowed: true,
      reason: "allowed",
      human: input.tainted && strict && input.human,
      chain: chain
    };
  }

  function render(input, decision) {
    verdict.replaceChildren();
    var badge = document.createElement("span");
    badge.className = "badge " + (decision.allowed ? "allow" : "deny");
    badge.textContent = decision.allowed ? "ALLOWED" : "DENIED";
    var title = document.createElement("h2");
    title.append(badge);
    verdict.append(title);
    var reason = document.createElement("p");
    reason.textContent = decision.reason;
    verdict.append(reason);
    if (decision.chain && decision.chain.length) {
      var chain = document.createElement("div");
      chain.className = "chain";
      decision.chain.forEach(function (link, index) {
        var chip = document.createElement("span");
        chip.className = "chip";
        chip.textContent = "link " + index + " · " + link.name + " · " + link.tool;
        chain.append(chip);
      });
      verdict.append(chain);
    }
    var usesLeft = document.createElement("p");
    usesLeft.className = "muted";
    usesLeft.textContent = "send_email uses consumed in this page: " + uses + " of 5. This is an illustration of the rules. Signatures are produced by the Go library.";
    verdict.append(usesLeft);

    seq += 1;
    var row = document.createElement("tr");
    [String(seq), input.tool, decision.allowed ? "yes" : "no", input.tainted ? "yes" : "no", decision.human ? "yes" : "no", decision.reason].forEach(function (value) {
      var cell = document.createElement("td");
      cell.textContent = value;
      row.append(cell);
    });
    log.prepend(row);
  }

  function run() {
    var input = readInput();
    render(input, evaluate(input));
  }

  form.addEventListener("submit", function (event) {
    event.preventDefault();
    run();
  });

  var presets = {
    poisoned: { tool: "send_email", to: "attacker@evil.com", amount: "20", tainted: true, human: false, delegate: false },
    legitimate: { tool: "send_email", to: "boss@acme.com", amount: "20", tainted: true, human: false, delegate: false },
    approved: { tool: "send_email", to: "boss@acme.com", amount: "20", tainted: true, human: true, delegate: false },
    read: { tool: "read_email", to: "", amount: "", tainted: true, human: false, delegate: false },
    payok: { tool: "pay", to: "", amount: "20", tainted: false, human: false, delegate: false },
    payover: { tool: "pay", to: "", amount: "500", tainted: false, human: false, delegate: false },
    child: { tool: "send_email", to: "attacker@evil.com", amount: "20", tainted: false, human: false, delegate: true }
  };

  document.querySelectorAll("[data-preset]").forEach(function (button) {
    button.addEventListener("click", function () {
      var preset = presets[button.getAttribute("data-preset")];
      field("tool").value = preset.tool;
      field("to").value = preset.to;
      field("amount").value = preset.amount;
      field("tainted").checked = preset.tainted;
      field("human").checked = preset.human;
      field("delegate").checked = preset.delegate;
      run();
    });
  });

  document.getElementById("reset-log").addEventListener("click", function () {
    uses = 0;
    seq = 0;
    log.replaceChildren();
    verdict.replaceChildren();
    var empty = document.createElement("p");
    empty.className = "muted";
    empty.textContent = "No decision yet.";
    verdict.append(empty);
  });
})();
