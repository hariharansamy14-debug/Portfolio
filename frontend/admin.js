(async () => {
  const root = document.getElementById("cms-root");
  const notice = document.getElementById("cms-notice");
  const path = location.pathname;

  async function api(url, options = {}) {
    const response = await fetch(url, options);
    if (response.status === 401) {
      location.href = "/admin/login";
      throw new Error("Please sign in again");
    }
    if (!response.ok) throw new Error(await response.text());
    return response.status === 204 ? null : response.json();
  }

  function escapeHtml(value) {
    const div = document.createElement("div");
    div.textContent = value == null ? "" : String(value);
    return div.innerHTML;
  }

  function notify(message, error = false) {
    notice.textContent = message;
    notice.className = "cms-notice " + (error ? "error" : "success");
  }

  function field(name, label, value = "", type = "text", options = []) {
    if (type === "textarea") {
      return `<label>${escapeHtml(label)}<textarea name="${name}" rows="4">${escapeHtml(value)}</textarea></label>`;
    }
    if (type === "select") {
      const selectedValue = String(value ?? "");
      return `<label>${escapeHtml(label)}<select name="${name}">${options.map(option =>
        `<option value="${escapeHtml(option.value)}" ${String(option.value) === selectedValue ? "selected" : ""}>${escapeHtml(option.label)}</option>`
      ).join("")}</select></label>`;
    }
    return `<label>${escapeHtml(label)}<input name="${name}" type="${type}" value="${escapeHtml(value)}"></label>`;
  }

  function checkbox(name, label, value) {
    return `<label class="checkbox-row"><input name="${name}" type="checkbox" ${Number(value) === 1 ? "checked" : ""}> ${escapeHtml(label)}</label>`;
  }

  async function collection(resource) {
    return api("/api/admin/" + resource);
  }

  async function saveCollection(resource, id, data) {
    const method = id ? "PUT" : "POST";
    const url = "/api/admin/" + resource + (id ? "?id=" + id : "");
    await api(url, {
      method,
      headers: {"Content-Type":"application/json"},
      body: JSON.stringify(data)
    });
    notify("Saved successfully.");
  }

  function renderGeneric(title, resource, fields, createLabel) {
    root.innerHTML = `<div class="admin-title"><div><p class="eyebrow">Content management</p><h1>${escapeHtml(title)}</h1></div></div>
      <div class="cms-layout"><section class="admin-panel"><div class="panel-heading"><p>01</p><h2>${escapeHtml(createLabel)}</h2></div><form id="create-form" class="admin-form"></form></section>
      <section class="admin-panel"><div class="panel-heading"><p>02</p><h2>Existing items</h2></div><div id="record-list"></div></section></div>`;
    const form = document.getElementById("create-form");
    const renderField = (item, name, value) => {
      const control = item.type === "checkbox"
        ? checkbox(name, item.label, value)
        : field(name, item.label, value, item.type, item.options);
      return control + (item.help ? `<small class="admin-help">${escapeHtml(item.help)}</small>` : "");
    };
    form.innerHTML = fields.map(item => renderField(item, item.name, item.type === "checkbox" ? (item.defaultChecked ? 1 : 0) : "")).join("") +
      `<button class="button" type="submit">${escapeHtml(createLabel)}</button>`;
    form.addEventListener("submit", async event => {
      event.preventDefault();
      const data = {};
      for (const item of fields) {
        const input = form.elements[item.name];
        data[item.name] = item.type === "checkbox" ? (input.checked ? 1 : 0) : input.value.trim();
      }
      if (Object.prototype.hasOwnProperty.call(data,"sort_order")) {
        data.sort_order = Number(data.sort_order || 999);
      } else {
        data.sort_order = 999;
      }
      try { await saveCollection(resource, null, data); form.reset(); await load(); }
      catch (error) { notify(error.message, true); }
    });
    async function load() {
      let rows;
      try { rows = await collection(resource); } catch (error) { notify(error.message, true); return; }
      const list = document.getElementById("record-list");
      if (!rows.length) { list.innerHTML = '<p class="admin-empty">No items yet.</p>'; return; }
      list.innerHTML = rows.map(row => `
        <article class="cms-record" data-id="${row.id}">
          <div class="cms-record-fields">${fields.map(item => {
            return renderField(item, item.name + "-" + row.id, row[item.name] == null ? "" : row[item.name]);
          }).join("")}</div>
          <div class="cms-record-actions">
            <button type="button" class="button cms-save">Save</button>
            <button type="button" class="delete-button cms-delete">Delete</button>
          </div>
        </article>`).join("");
      list.querySelectorAll(".cms-record").forEach(record => {
        record.querySelector(".cms-save").addEventListener("click", async () => {
          const data = {};
          fields.forEach(item => {
            const input = record.querySelector(`[name="${item.name}-${record.dataset.id}"]`);
            data[item.name] = item.type === "checkbox" ? (input.checked ? 1 : 0) : input.value.trim();
          });
          try { await saveCollection(resource, record.dataset.id, data); await load(); }
          catch (error) { notify(error.message, true); }
        });
        record.querySelector(".cms-delete").addEventListener("click", async () => {
          if (!confirm("Delete this item?")) return;
          try { await api(`/api/admin/${resource}?id=${record.dataset.id}`, {method:"DELETE"}); notify("Deleted."); await load(); }
          catch (error) { notify(error.message, true); }
        });
      });
    }
    load();
  }

  async function renderSettings(title, keys) {
    const settings = await api("/api/admin/settings");
    root.innerHTML = `<div class="admin-title"><div><p class="eyebrow">Content management</p><h1>${escapeHtml(title)}</h1></div></div>
      <section class="admin-panel cms-settings"><form id="settings-form" class="admin-form"></form></section>`;
    const form = document.getElementById("settings-form");
    form.innerHTML = keys.map(item => item.type === "checkbox"
      ? checkbox(item.key, item.label, settings[item.key])
      : field(item.key, item.label, settings[item.key] || "", item.type || "text")
    ).join("") + '<button class="button" type="submit">Save changes</button>';
    form.addEventListener("submit", async event => {
      event.preventEvent?.();
      event.preventDefault();
      const data = {};
      keys.forEach(item => {
        const input = form.elements[item.key];
        data[item.key] = item.type === "checkbox" ? (input.checked ? "1" : "0") : input.value;
      });
      try { await api("/api/admin/settings", {method:"PUT",headers:{"Content-Type":"application/json"},body:JSON.stringify(data)}); notify("Saved successfully."); }
      catch (error) { notify(error.message, true); }
    });
  }

  async function renderProfile() {
    const settings = await api("/api/admin/settings");
    const editable = [
      {key:"brand_name",label:"Brand name"},
      {key:"brand_short",label:"Brand initials"},
      {key:"hero_heading",label:"Main heading"},
      {key:"hero_subtitle",label:"Hero subtitle",type:"textarea"},
      {key:"availability",label:"Availability text"},
      {key:"location",label:"Location"},
      {key:"email",label:"Contact email"},
      {key:"phone",label:"Phone"},
      {key:"github",label:"GitHub URL",type:"url"},
      {key:"linkedin",label:"LinkedIn URL",type:"url"},
      {key:"profile_image",label:"Profile image URL"},
      {key:"profile_image_alt",label:"Profile image alt text"}
    ];
    root.innerHTML = `<div class="admin-title"><div><p class="eyebrow">Portfolio identity</p><h1>Profile & contact</h1></div></div>
      <form id="profile-form" class="profile-editor-layout">
        <section class="admin-panel"><div class="panel-heading"><p>01</p><h2>Profile details</h2></div><div class="admin-form">
          ${editable.map(item => field(item.key,item.label,settings[item.key] || "",item.type || "text")).join("")}
          <label>Upload a new profile image<input id="profile-image-file" type="file" accept="image/jpeg,image/png,image/webp,image/gif"></label>
          <p class="admin-help">Choose a photo, adjust its crop, then save the profile.</p>
        </div></section>
        <section class="admin-panel"><div class="panel-heading"><p>02</p><h2>Profile image crop</h2></div>
          <div class="profile-crop-layout">
            <div class="profile-crop-preview"><img id="profile-crop-image" src="${escapeHtml(settings.profile_image || "/uploads/profile.png")}" alt="${escapeHtml(settings.profile_image_alt || "Profile image preview")}"></div>
            <div class="crop-controls">
              <label for="crop-x">Horizontal position <output id="crop-x-value" class="crop-value"></output><input id="crop-x" type="range" min="0" max="100" value="${escapeHtml(settings.profile_image_x || "50")}"></label>
              <label for="crop-y">Vertical position <output id="crop-y-value" class="crop-value"></output><input id="crop-y" type="range" min="0" max="100" value="${escapeHtml(settings.profile_image_y || "24")}"></label>
              <label for="crop-zoom">Zoom <output id="crop-zoom-value" class="crop-value"></output><input id="crop-zoom" type="range" min="1" max="2" step="0.01" value="${escapeHtml(settings.profile_image_zoom || "1")}"></label>
            </div>
          </div>
        </section>
        <div class="profile-form-actions"><button class="button" type="submit">Save profile</button></div>
      </form>`;

    const form = document.getElementById("profile-form");
    const imageUrl = form.elements.profile_image;
    const preview = document.getElementById("profile-crop-image");
    const cropX = document.getElementById("crop-x");
    const cropY = document.getElementById("crop-y");
    const cropZoom = document.getElementById("crop-zoom");
    function updatePreview() {
      preview.src = imageUrl.value.trim() || "/uploads/profile.png";
      preview.alt = form.elements.profile_image_alt.value || "Profile image preview";
      preview.style.objectPosition = `${cropX.value}% ${cropY.value}%`;
      preview.style.transform = `scale(${cropZoom.value})`;
      document.getElementById("crop-x-value").textContent = `${cropX.value}%`;
      document.getElementById("crop-y-value").textContent = `${cropY.value}%`;
      document.getElementById("crop-zoom-value").textContent = `${Number(cropZoom.value).toFixed(2)}×`;
    }
    [imageUrl,form.elements.profile_image_alt,cropX,cropY,cropZoom].forEach(input => input.addEventListener("input",updatePreview));
    updatePreview();

    document.getElementById("profile-image-file").addEventListener("change", async event => {
      const file = event.currentTarget.files[0];
      if (!file) return;
      const data = new FormData();
      data.append("file",file);
      try {
        notify("Uploading profile image…");
        const uploaded = await api("/api/admin/upload",{method:"POST",body:data});
        imageUrl.value = uploaded.url;
        updatePreview();
        notify("Image uploaded. Save the profile to publish it.");
      } catch (error) {
        notify(error.message,true);
      }
    });

    form.addEventListener("submit",async event => {
      event.preventDefault();
      const data = {};
      editable.forEach(item => { data[item.key] = form.elements[item.key].value.trim(); });
      data.profile_image_x = cropX.value;
      data.profile_image_y = cropY.value;
      data.profile_image_zoom = cropZoom.value;
      try {
        await api("/api/admin/settings",{method:"PUT",headers:{"Content-Type":"application/json"},body:JSON.stringify(data)});
        notify("Profile saved. The public profile image is updated.");
      } catch (error) {
        notify(error.message,true);
      }
    });
  }

  async function renderTheme() {
    const settings = await api("/api/admin/settings");
    let theme = {};
    try { theme = JSON.parse(settings.theme || "{}"); } catch (_) {}
    root.innerHTML = `<div class="admin-title"><div><p class="eyebrow">Appearance</p><h1>Theme editor</h1></div></div>
      <div class="cms-theme-layout"><section class="admin-panel"><form id="theme-form" class="admin-form">
        ${field("primary","Primary color",theme.primary || "#596b52","color")}
        ${field("secondary","Secondary/accent color",theme.secondary || "#a56e4a","color")}
        ${field("text","Text color",theme.text || "#292a26","color")}
        ${field("muted","Muted text",theme.muted || "#71695e","color")}
        ${field("background","Background",theme.background || "#f5f0e7","color")}
        ${field("surface","Surface",theme.surface || "#fffcf6","color")}
        ${field("font","Body font",theme.font || "DM Sans","select",[
          {value:"DM Sans",label:"DM Sans"}, {value:"Arial",label:"Arial"}, {value:"system-ui",label:"System UI"}
        ])}
        ${field("headingFont","Heading font",theme.headingFont || "Newsreader","select",[
          {value:"Newsreader",label:"Newsreader"}, {value:"Georgia",label:"Georgia"}, {value:"Arial",label:"Arial"}
        ])}
        ${field("contentWidth","Content width",theme.contentWidth || "1120","number")}
        ${field("sectionSpacing","Section spacing",theme.sectionSpacing || "72","number")}
        ${field("radius","Button border radius",theme.radius || "0","number")}
        ${checkbox("dark","Dark theme",theme.dark || 0)}
        <button class="button" type="submit">Save theme</button>
      </form></section><section class="theme-preview"><p class="eyebrow">Live preview</p><h2>Classic portfolio</h2><p>This preview reflects your selected palette and button styling.</p><button class="button" type="button">Primary action</button></section></div>`;
    const form = document.getElementById("theme-form");
    const preview = document.querySelector(".theme-preview");
    function applyPreview() {
      const data = Object.fromEntries(new FormData(form));
      preview.style.setProperty("--preview-primary", data.primary);
      preview.style.setProperty("--preview-bg", form.elements.dark.checked ? "#20231f" : data.background);
      preview.style.setProperty("--preview-text", form.elements.dark.checked ? "#f2eee6" : data.text);
      preview.style.setProperty("--preview-radius", data.radius + "px");
    }
    form.addEventListener("input", applyPreview);
    applyPreview();
    form.addEventListener("submit", async event => {
      event.preventEvent?.();
      event.preventDefault();
      const data = {};
      for (const input of form.elements) {
        if (!input.name) continue;
        data[input.name] = input.type === "checkbox" ? (input.checked ? "1" : "0") : input.value;
      }
      try { await api("/api/admin/settings",{method:"PUT",headers:{"Content-Type":"application/json"},body:JSON.stringify({theme:JSON.stringify(data)})}); notify("Theme saved."); }
      catch (error) { notify(error.message, true); }
    });
  }

  async function renderMedia() {
    root.innerHTML = `<div class="admin-title"><div><p class="eyebrow">Assets</p><h1>Media library</h1></div></div>
      <section class="admin-panel"><form id="upload-form" class="admin-form"><label>Upload image or PDF<input type="file" name="file" accept="image/jpeg,image/png,image/webp,image/gif,application/pdf" required></label><button class="button">Upload</button></form><div id="media-grid" class="media-grid"></div></section>`;
    document.getElementById("upload-form").addEventListener("submit", async event => {
      event.preventDefault();
      const formData = new FormData(event.currentTarget);
      try { await api("/api/admin/upload",{method:"POST",body:formData}); notify("Uploaded."); load(); event.currentTarget.reset(); }
      catch (error) { notify(error.message, true); }
    });
    async function load() {
      const rows = await collection("media");
      document.getElementById("media-grid").innerHTML = rows.map(row => `
        <article class="media-card">
          ${row.mime_type.startsWith("image") ? `<img src="${escapeHtml(row.url)}" alt="${escapeHtml(row.alt_text || row.name)}">` : `<div class="pdf-preview">PDF</div>`}
          <label>Alt text<input name="alt-${row.id}" value="${escapeHtml(row.alt_text || "")}"></label>
          <input name="url-${row.id}" readonly value="${escapeHtml(row.url)}">
          <button type="button" class="button media-save" data-id="${row.id}">Save alt text</button>
        </article>`).join("");
      document.querySelectorAll(".media-save").forEach(button => button.addEventListener("click", async () => {
        const id = button.dataset.id;
        const alt = document.querySelector(`[name="alt-${id}"]`).value;
        try { await saveCollection("media",id,{alt_text:alt}); await load(); } catch(error) { notify(error.message,true); }
      }));
    }
    load();
  }

  async function renderMessages() {
    const rows = await collection("messages");
    root.innerHTML = `<div class="admin-title"><div><p class="eyebrow">Inbox</p><h1>Messages</h1></div></div>
      <section class="admin-panel">${rows.map(row => `<article class="cms-record message-record ${row.read_at ? "read" : "unread"}">
        <div><h3>${escapeHtml(row.name)} &lt;${escapeHtml(row.email)}&gt;</h3><p>${escapeHtml(row.message)}</p><small>${escapeHtml(row.created_at || "")}</small></div>
        <div class="cms-record-actions"><button class="button message-read" data-id="${row.id}" data-read="${row.read_at ? "0":"1"}">${row.read_at ? "Mark unread":"Mark read"}</button>
        <button class="delete-button message-delete" data-id="${row.id}">Delete</button></div>
      </article>`).join("") || '<p class="admin-empty">No messages yet.</p>'}</section>`;
    root.querySelectorAll(".message-read").forEach(button => button.addEventListener("click", async () => {
      await api(`/api/admin/messages?id=${button.dataset.id}`,{method:"PUT",headers:{"Content-Type":"application/json"},body:JSON.stringify({read:button.dataset.read==="1"})}); renderMessages();
    }));
    root.querySelectorAll(".message-delete").forEach(button => button.addEventListener("click", async () => {
      if (!confirm("Delete this message?")) return;
      await api(`/api/admin/messages?id=${button.dataset.id}`,{method:"DELETE"}); renderMessages();
    }));
  }

  document.querySelectorAll("[data-admin-route]").forEach(link => {
    if (path === link.dataset.adminRoute) link.classList.add("active");
  });
  document.getElementById("logout").addEventListener("click", async () => {
    await api("/api/admin/logout",{method:"POST"});
    location.href="/admin/login";
  });

  const title = path.split("/").pop();
  document.getElementById("admin-location").textContent = title ? title.charAt(0).toUpperCase()+title.slice(1) : "Dashboard";

  try {
    if (path.endsWith("/dashboard")) {
      root.innerHTML = '<div class="admin-title"><div><p class="eyebrow">Content management</p><h1>Portfolio dashboard</h1></div></div><div class="dashboard-cards"><a href="/admin/projects"><span>Projects</span><b>Manage</b></a><a href="/admin/sections"><span>Sections</span><b>Arrange</b></a><a href="/admin/messages"><span>Messages</span><b>Inbox</b></a><a href="/admin/theme"><span>Theme</span><b>Customize</b></a></div>';
    } else if (path.endsWith("/projects")) {
      renderGeneric("Projects","projects",[
        {name:"title",label:"Project name"}, {name:"description",label:"Description",type:"textarea"},
        {name:"technologies",label:"Technologies"}, {name:"image_url",label:"Image URL"},
        {name:"project_url",label:"Project URL"}, {name:"repo_url",label:"Repository URL"},
        {name:"featured",label:"Featured",type:"checkbox"}, {name:"published",label:"Published",type:"checkbox",defaultChecked:true},
        {name:"sort_order",label:"Display order",type:"number"}
      ],"Add project");
    } else if (path.endsWith("/skills")) {
      renderGeneric("Skills","skills",[
        {name:"name",label:"Skill name"}, {name:"category",label:"Category"},
        {name:"description",label:"Description",type:"textarea"}, {name:"proficiency",label:"Proficiency label"},
        {name:"visible",label:"Visible",type:"checkbox",defaultChecked:true}, {name:"sort_order",label:"Display order",type:"number"}
      ],"Add skill");
    } else if (path.endsWith("/experience")) {
      renderGeneric("Experience","experience",[
        {name:"role",label:"Role"}, {name:"company",label:"Company"},
        {name:"start_date",label:"Start date"}, {name:"end_date",label:"End date"},
        {name:"status",label:"Status",type:"select",options:[
          {value:"",label:"Do not display status"},
          {value:"Current",label:"Current"},
          {value:"Completed",label:"Completed"}
        ]},
        {name:"description",label:"Description",type:"textarea"},
        {name:"technologies",label:"Technologies"}, {name:"visible",label:"Visible",type:"checkbox",defaultChecked:true},
        {name:"sort_order",label:"Display order",type:"number"}
      ],"Add experience");
    } else if (path.endsWith("/education")) {
      renderGeneric("Education","education",[
        {name:"institution",label:"Institution"}, {name:"qualification",label:"Qualification"},
        {name:"course",label:"Course or degree"}, {name:"start_date",label:"Start date"},
        {name:"end_date",label:"End date"}, {name:"result",label:"CGPA / percentage"},
        {name:"description",label:"Description",type:"textarea"}, {name:"visible",label:"Visible",type:"checkbox",defaultChecked:true},
        {name:"sort_order",label:"Display order",type:"number"}
      ],"Add education");
    } else if (path.endsWith("/certifications")) {
      renderGeneric("Certifications","certifications",[
        {name:"title",label:"Certification name"}, {name:"organization",label:"Issuing organization"},
        {name:"issue_date",label:"Issue date"}, {name:"credential_url",label:"Credential URL"},
        {name:"image_url",label:"Certificate image URL"}, {name:"published",label:"Published",type:"checkbox",defaultChecked:true},
        {name:"sort_order",label:"Display order",type:"number"}
      ],"Add certification");
    } else if (path.endsWith("/navigation")) {
      renderGeneric("Navigation","navigation",[
        {name:"label",label:"Label"}, {name:"url",label:"Link"}, {name:"visible",label:"Visible",type:"checkbox",defaultChecked:true},
        {name:"sort_order",label:"Display order",type:"number"}
      ],"Add navigation item");
    } else if (path.endsWith("/sections")) {
      renderGeneric("Sections","sections",[
        {name:"key",label:"Section key"}, {name:"title",label:"Section title"},
        {name:"section_type",label:"Section type",type:"select",options:[
          {value:"skills",label:"Skills list"}, {value:"projects",label:"Projects list"},
          {value:"experience",label:"Experience list"}, {value:"education",label:"Education list"},
          {value:"contact",label:"Contact"}, {value:"text",label:"Text"},
          {value:"image_text",label:"Image with text"}, {value:"statistics",label:"Statistics"},
          {value:"project_list",label:"Project list"}, {value:"call_to_action",label:"Call to action"}
        ]},
        {name:"content",label:"Content JSON",type:"textarea",help:'Supported shapes: text {"body":"..."}, image_text {"body":"...","image_url":"/uploads/image.png"}, statistics {"items":[{"value":"10+","label":"Projects"}]}, call_to_action {"body":"...","button_label":"Contact","button_url":"#contact"}. '},
        {name:"sort_order",label:"Display order",type:"number"},
        {name:"visible",label:"Visible",type:"checkbox",defaultChecked:true}
      ],"Add section");
    } else if (path.endsWith("/messages")) renderMessages();
    else if (path.endsWith("/media")) renderMedia();
    else if (path.endsWith("/theme")) renderTheme();
    else if (path.endsWith("/profile")) renderProfile();
    else if (path.endsWith("/resume")) renderSettings("Resume",[
      {key:"resume_url",label:"Resume PDF URL"}, {key:"resume_label",label:"Download button label"},
      {key:"resume_visible",label:"Resume download visible",type:"checkbox"}
    ]);
    else if (path.endsWith("/pages")) renderSettings("Pages",[
      {key:"site_title",label:"Website title"}, {key:"description",label:"Meta description",type:"textarea"},
      {key:"social_image",label:"Social sharing image"}
    ]);
    else renderSettings("Global settings",[
      {key:"site_title",label:"Website title"}, {key:"brand_name",label:"Brand name"},
      {key:"footer_text",label:"Footer text"}, {key:"copyright_text",label:"Copyright text/year"},
      {key:"footer_visibility",label:"Footer visible",type:"checkbox"},
      {key:"contact_title",label:"Contact title"}, {key:"contact_description",label:"Contact description",type:"textarea"},
      {key:"contact_name_label",label:"Name field label"}, {key:"contact_name_placeholder",label:"Name placeholder"},
      {key:"contact_email_label",label:"Email field label"}, {key:"contact_email_placeholder",label:"Email placeholder"},
      {key:"contact_message_label",label:"Message field label"}, {key:"contact_message_placeholder",label:"Message placeholder"},
      {key:"contact_submit_label",label:"Contact submit button"}, {key:"contact_success",label:"Form success message"},
      {key:"contact_error",label:"Form error message",type:"textarea"}, {key:"hero_primary_label",label:"Primary button label"},
      {key:"hero_primary_url",label:"Primary button URL"}, {key:"hero_secondary_label",label:"Secondary button label"},
      {key:"hero_secondary_url",label:"Secondary button URL"}
    ]);
  } catch (error) {
    notify(error.message, true);
  }
})();
