const form = document.getElementById("form");
const note = document.getElementById("status");
const menuButton = document.querySelector(".menu-button");
const navLinks = document.querySelector(".nav-links");
let publicSettings = {};

const year = document.getElementById("year");
if (year) year.textContent = new Date().getFullYear();
menuButton?.addEventListener("click", () => {
  const open = menuButton.getAttribute("aria-expanded") === "true";
  menuButton.setAttribute("aria-expanded", String(!open));
  navLinks?.classList.toggle("is-open", !open);
});
navLinks?.querySelectorAll("a").forEach((link) => link.addEventListener("click", () => {
  menuButton?.setAttribute("aria-expanded", "false");
  navLinks.classList.remove("is-open");
}));

form?.addEventListener("submit", async (event) => {
  event.preventDefault();
  const data = Object.fromEntries(new FormData(form));
  const submit = form.querySelector("button[type='submit']");
  submit.disabled = true;
  submit.textContent = "Sending…";
  note.textContent = "";
  try {
    const response = await fetch("/api/contact", {
      method: "POST",
      headers: {"Content-Type":"application/json"},
      body: JSON.stringify(data)
    });
    if (!response.ok) throw new Error(await response.text());
    const result = await response.json();
    form.reset();
    note.textContent = result.message || "Message sent. Thank you!";
  } catch (error) {
    console.error("Could not submit the contact message.", error);
    note.textContent = publicSettings.contact_error || error.message || "The message could not be sent.";
  } finally {
    submit.disabled = false;
    submit.innerHTML = escapeHtml(publicSettings.contact_submit_label || "Send message") + ' <span aria-hidden="true">↗</span>';
  }
});

function text(selector, value) {
  if (value !== undefined && value !== null) {
    const element = document.querySelector(selector);
    if (element) element.textContent = String(value);
  }
}

function safeHref(value) {
  if (typeof value !== "string") return "";
  const href = value.trim();
  if (/^https?:\/\//i.test(href)) return externalURL(href);
  if ((href.startsWith("/") && !href.startsWith("//") && !href.includes("\\")) ||
      href.startsWith("#") || /^mailto:[^\s]+$/i.test(href) || /^tel:[+\d(). -]+$/i.test(href)) return href;
  return "";
}

function externalURL(value) {
  if (typeof value !== "string" || !/^https?:\/\//i.test(value.trim())) return "";
  try {
    const url = new URL(value);
    return url.protocol === "https:" || url.protocol === "http:" ? url.href : "";
  } catch (_) {
    return "";
  }
}

function applyTheme(theme) {
  const root = document.documentElement;
  if (!theme) return;
  const dark = String(theme.dark) === "1" || theme.dark === true;
  const color = (value, fallback) => /^#[\da-f]{3,8}$/i.test(value || "") ? value : fallback;
  const width = Math.min(1600,Math.max(720,Number.parseInt(theme.contentWidth,10) || 1120));
  const spacing = Math.min(160,Math.max(24,Number.parseInt(theme.sectionSpacing,10) || 72));
  const radius = Math.min(32,Math.max(0,Number.parseInt(theme.radius,10) || 0));
  root.dataset.theme = dark ? "dark" : "light";
  root.style.setProperty("--olive", color(theme.primary,"#596b52"));
  root.style.setProperty("--terracotta", color(theme.secondary,"#a56e4a"));
  root.style.setProperty("--text", dark ? "#f2eee6" : color(theme.text,"#292a26"));
  root.style.setProperty("--muted", dark ? "#b7b2a8" : color(theme.muted,"#71695e"));
  root.style.setProperty("--bg", dark ? "#20231f" : color(theme.background,"#f5f0e7"));
  root.style.setProperty("--surface", dark ? "#282c26" : color(theme.surface,"#fffcf6"));
  root.style.setProperty("--alt", dark ? "#30362e" : "#eee6da");
  root.style.setProperty("--border", dark ? "#444a3f" : "#d8cfc1");
  root.style.setProperty("--grid", dark ? "rgba(220, 225, 213, 0.07)" : "rgba(75, 68, 57, 0.08)");
  root.style.setProperty("--header-bg", dark ? "rgba(40, 44, 38, .96)" : "rgba(255, 252, 246, .94)");
  root.style.setProperty("--content-width", width + "px");
  root.style.setProperty("--section-spacing", spacing + "px");
  root.style.setProperty("--button-radius", radius + "px");
  root.style.setProperty("--sans", `"${theme.font || "DM Sans"}", system-ui, sans-serif`);
  root.style.setProperty("--serif", `"${theme.headingFont || "Newsreader"}", Georgia, serif`);
}

function element(tagName, className, value) {
  const node = document.createElement(tagName);
  if (className) node.className = className;
  if (value !== undefined && value !== null) node.textContent = String(value);
  return node;
}

function assetURL(value) {
  const url = safeHref(value);
  return url && !url.startsWith("#") && !/^(mailto:|tel:)/i.test(url) ? url : "";
}

function isImageAsset(url, mimeType) {
  return mimeType ? String(mimeType).toLowerCase().startsWith("image/") : !/\.pdf(?:[?#]|$)/i.test(url);
}

function renderProjectCards(projects) {
  return (projects || []).map((project, index) => {
    const card = element("article", "project-card" + (String(project.featured) === "1" ? " is-featured" : ""));
    const imageURL = assetURL(project.image_url);
    if (imageURL && isImageAsset(imageURL,project.image_mime)) {
      card.classList.add("has-image");
      const image = element("img", "project-image");
      image.src = imageURL;
      image.alt = project.image_alt || project.title || "Project image";
      image.loading = "lazy";
      card.appendChild(image);
    }
    card.appendChild(element("p", "project-index", String(index + 1).padStart(2,"0")));
    if (String(project.featured) === "1") card.appendChild(element("span", "project-featured", "Featured"));
    card.appendChild(element("h3", "", project.title));
    if (project.description) card.appendChild(element("p", "project-description", project.description));
    if (project.technologies) card.appendChild(element("p", "project-technologies", project.technologies));
    const links = element("div", "project-links");
    [
      {label:"View project",url:project.project_url},
      {label:"Repository",url:project.repo_url}
    ].forEach(item => {
      const href = safeHref(item.url);
      if (!href) return;
      const link = element("a", "card-link", item.label + " ↗");
      link.href = href;
      if (/^https?:\/\//i.test(href)) {
        link.target = "_blank";
        link.rel = "noopener noreferrer";
      }
      links.appendChild(link);
    });
    if (!links.childElementCount) {
      const link = element("a", "card-link", "Discuss project ↗");
      link.href = "#contact";
      links.appendChild(link);
    }
    card.appendChild(links);
    return card;
  });
}

function renderSkills(skills) {
  return (skills || []).map(skill => {
    const item = element("li");
    item.append(element("h3", "", skill.category || skill.name), element("p", "", skill.name || ""));
    if (skill.description) item.appendChild(element("p", "skill-description", skill.description));
    if (skill.proficiency) item.appendChild(element("p", "skill-proficiency", skill.proficiency));
    return item;
  });
}

function renderExperience(entries) {
  return (entries || []).map(entry => {
    const article = element("article", "timeline-entry");
    const period = [entry.start_date, entry.end_date].filter(Boolean).join("—");
    const meta = element("p", "entry-meta", entry.status || period);
    if (!meta.textContent) meta.hidden = true;
    const details = element("div");
    details.append(element("h3", "", entry.role), element("p", "entry-place", entry.company));
    if (entry.description) details.appendChild(element("p", "", entry.description));
    if (entry.technologies) details.appendChild(element("p", "entry-technologies", entry.technologies));
    article.append(meta, details);
    return article;
  });
}

function renderEducation(entries) {
  return (entries || []).map(entry => {
    const item = element("li");
    const period = [entry.start_date, entry.end_date].filter(Boolean).join("—");
    const meta = element("p", "entry-meta", period);
    if (!period) meta.hidden = true;
    const qualification = [entry.qualification, entry.course].filter(Boolean).join(" ");
    const details = [entry.institution, entry.description, entry.result].filter(Boolean).join(" · ");
    item.append(meta, element("h3", "", qualification), element("p", "", details));
    return item;
  });
}

function renderCertifications(certifications) {
  return (certifications || []).map((cert, index) => {
    const item = element("li");
    item.appendChild(element("span", "", String(index + 1).padStart(2,"0")));
    const copy = element("p");
    const credentialURL = safeHref(cert.credential_url);
    const title = credentialURL ? element("a", "", cert.title) : element("span", "", cert.title);
    if (credentialURL) {
      title.href = credentialURL;
      if (/^https?:\/\//i.test(credentialURL)) {
        title.target = "_blank";
        title.rel = "noopener noreferrer";
      }
    }
    copy.appendChild(title);
    const details = [cert.organization, cert.issue_date].filter(Boolean).join(" · ");
    if (details) copy.appendChild(element("small", "", details));
    const imageURL = assetURL(cert.image_url);
    if (imageURL && isImageAsset(imageURL,cert.image_mime)) {
      const image = element("img", "certificate-image");
      image.src = imageURL;
      image.alt = cert.image_alt || cert.title || "Certificate";
      image.loading = "lazy";
      item.appendChild(image);
    } else if (imageURL) {
      const fileLink = element("a", "certificate-file", "View certificate file");
      fileLink.href = imageURL;
      if (/^https?:\/\//i.test(imageURL)) {
        fileLink.target = "_blank";
        fileLink.rel = "noopener noreferrer";
      }
      item.appendChild(fileLink);
    }
    item.appendChild(copy);
    return item;
  });
}

function sectionContent(section) {
  try {
    const content = JSON.parse(section.content || "{}");
    return content && typeof content === "object" && !Array.isArray(content) ? content : {};
  } catch (_) {
    return {};
  }
}

function sectionHeading(title, number) {
  const heading = element("div", "section-heading");
  heading.append(element("p", "section-number", number), element("h2", "", title));
  return heading;
}

function renderConfiguredSection(config, data, settings) {
  const content = sectionContent(config);
  const type = config.section_type;
  const section = element("section", "section-shell custom-section " + type + "-section");
  section.id = config.key;
  section.appendChild(sectionHeading(config.title || "", String(config.sort_order || "").padStart(2,"0")));

  if (type === "text") {
    section.appendChild(element("div", "custom-copy", content.body || content.text || content.description || ""));
  } else if (type === "image_text") {
    const layout = element("div", "image-text-layout");
    const imageURL = assetURL(content.image_url);
    if (imageURL) {
      const image = element("img", "custom-image");
      image.src = imageURL;
      image.alt = content.image_alt || config.title || "";
      image.loading = "lazy";
      layout.appendChild(image);
    }
    layout.appendChild(element("p", "custom-copy", content.body || content.text || content.description || ""));
    section.appendChild(layout);
  } else if (type === "statistics") {
    const grid = element("div", "statistics-grid");
    (Array.isArray(content.items) ? content.items : []).forEach(item => {
      const card = element("article", "statistic-card");
      card.append(element("strong", "", item.value), element("span", "", item.label));
      grid.appendChild(card);
    });
    section.appendChild(grid);
  } else if (type === "call_to_action") {
    section.appendChild(element("p", "custom-copy", content.body || content.text || ""));
    const href = safeHref(content.button_url);
    if (href && content.button_label) {
      const link = element("a", "button", content.button_label);
      link.href = href;
      section.appendChild(link);
    }
  } else if (type === "project_list" || type === "projects") {
    const grid = element("div", "project-grid");
    grid.append(...renderProjectCards(data.projects));
    section.appendChild(grid);
  } else if (type === "skills") {
    const layout = element("div", "skills-layout");
    layout.append(element("p", "section-intro", content.intro || ""), element("ul", "skill-list"));
    layout.querySelector(".skill-list").append(...renderSkills(data.skills));
    section.appendChild(layout);
  } else if (type === "experience") {
    section.append(...renderExperience(data.experience));
  } else if (type === "education") {
    const layout = element("div", "education-layout");
    const timeline = element("ul", "timeline");
    timeline.append(...renderEducation(data.education));
    layout.appendChild(timeline);
    section.appendChild(layout);
  } else if (type === "contact") {
    section.appendChild(element("p", "custom-copy", content.body || settings.contact_description || ""));
    const email = safeHref(settings.email ? "mailto:" + settings.email : "");
    if (email) {
      const link = element("a", "email-link", settings.email);
      link.href = email;
      section.appendChild(link);
    }
  }
  return section;
}

function applySections(sections, data, settings) {
  const main = document.querySelector("main");
  if (!main) return;
  const originals = Array.from(main.children).filter(node => node.tagName === "SECTION");
  const originalByID = new Map(originals.map(node => [node.id, node]));
  const ordered = [];
  const sorted = (sections || []).slice().sort((a,b) => Number(a.sort_order || 0) - Number(b.sort_order || 0));

  sorted.forEach(config => {
    if (!config.key) return;
    const current = originalByID.get(config.key);
    const visible = String(config.visible) !== "0";
    if (config.key === "about") {
      if (current) {
        current.hidden = !visible;
        if (config.title !== undefined) text("#about h1", config.title);
        ordered.push(current);
      }
      return;
    }
    if (!visible) {
      if (current) current.hidden = true;
      return;
    }

    let section;
    if (current && config.section_type === config.key) {
      section = current;
      section.hidden = false;
      const title = section.querySelector(".section-heading h2");
      if (title && config.title !== undefined) title.textContent = config.title;
      if (config.key === "skills") {
        const content = sectionContent(config);
        const intro = section.querySelector(".section-intro");
        if (intro && typeof content.intro === "string") intro.textContent = content.intro;
      }
    } else {
      section = renderConfiguredSection(config, data, settings);
      if (current) current.replaceWith(section);
    }
    ordered.push(section);
  });

  const hero = originalByID.get("about");
  main.replaceChildren(...(hero ? [hero] : []), ...ordered.filter(section => section !== hero));
}

async function loadContent() {
  try {
    const response = await fetch("/api/public");
    if (!response.ok) throw new Error("The public content could not be loaded (" + response.status + ").");
    const data = await response.json();
    const settings = data.settings || {};
    publicSettings = settings;
    if (settings.site_title) document.title = settings.site_title;
    const description = document.querySelector('meta[name="description"]');
    if (description) description.content = settings.description || description.content;
    const ogTitle = document.querySelector('meta[property="og:title"]');
    const ogDescription = document.querySelector('meta[property="og:description"]');
    const ogImage = document.querySelector('meta[property="og:image"]');
    if (ogTitle && settings.site_title) ogTitle.content = settings.site_title;
    if (ogDescription && settings.description) ogDescription.content = settings.description;
    if (ogImage) ogImage.content = assetURL(settings.social_image);
    text(".brand b", settings.brand_name);
    text(".brand span", settings.brand_short);
    text(".hero h1", settings.hero_heading);
    text(".hero-lede", settings.hero_subtitle);
    text(".eyebrow-label", settings.availability);
    text(".contact-copy h2", settings.contact_title);
    text(".contact-copy > p:not(.section-number)", settings.contact_description);
    text(".email-link", settings.email);
    text("#copyright-text", settings.copyright_text === undefined
      ? "© " + new Date().getFullYear() + " " + (settings.brand_name || "Portfolio")
      : settings.copyright_text);
    text("footer > div p", settings.footer_text);
    const footer = document.querySelector("footer");
    if (footer) footer.hidden = String(settings.footer_visibility) === "0";
    const emailLink = document.querySelector(".email-link");
    if (emailLink) {
      emailLink.hidden = !settings.email;
      emailLink.textContent = settings.email || "";
      if (settings.email) emailLink.href = safeHref("mailto:" + settings.email);
      else emailLink.removeAttribute("href");
    }
    const location = document.querySelector(".profile-location");
    if (location) {
      location.hidden = !settings.location;
      if (settings.location) location.querySelector("dd").textContent = settings.location;
    }
    const phoneLink = document.getElementById("phone-link");
    if (phoneLink) {
      const phone = typeof settings.phone === "string" ? settings.phone.trim() : "";
      const dial = phone.replace(/[^\d+(). -]/g,"");
      phoneLink.hidden = !phone || !/\d/.test(dial);
      phoneLink.textContent = phone;
      if (!phoneLink.hidden) phoneLink.href = safeHref("tel:" + dial);
      else phoneLink.removeAttribute("href");
    }
    const nameLabel = document.getElementById("name-label");
    const emailLabel = document.getElementById("email-label");
    const messageLabel = document.getElementById("message-label");
    const nameInput = document.getElementById("name");
    const emailInput = document.getElementById("email");
    const messageInput = document.getElementById("message");
    const submitButton = document.getElementById("contact-submit");
    if (nameLabel && settings.contact_name_label !== undefined) nameLabel.textContent = settings.contact_name_label;
    if (emailLabel && settings.contact_email_label !== undefined) emailLabel.textContent = settings.contact_email_label;
    if (messageLabel && settings.contact_message_label !== undefined) messageLabel.textContent = settings.contact_message_label;
    if (nameInput && settings.contact_name_placeholder !== undefined) nameInput.placeholder = settings.contact_name_placeholder;
    if (emailInput && settings.contact_email_placeholder !== undefined) emailInput.placeholder = settings.contact_email_placeholder;
    if (messageInput && settings.contact_message_placeholder !== undefined) messageInput.placeholder = settings.contact_message_placeholder;
    if (submitButton) submitButton.innerHTML = escapeHtml(settings.contact_submit_label || "Send message") + ' <span aria-hidden="true">↗</span>';
    const socialLinks = document.getElementById("social-links");
    if (socialLinks) {
      const profiles = [
        {label:"GitHub",url:externalURL(settings.github)},
        {label:"LinkedIn",url:externalURL(settings.linkedin)}
      ].filter(profile => profile.url);
      socialLinks.replaceChildren(...profiles.map(profile => {
        const link = document.createElement("a");
        link.href = profile.url;
        link.target = "_blank";
        link.rel = "noopener noreferrer";
        link.textContent = profile.label;
        return link;
      }));
      socialLinks.hidden = profiles.length === 0;
    }
    const profileImage = document.querySelector(".profile-image");
    if (profileImage) {
      profileImage.src = settings.profile_image || "/uploads/profile.png";
      profileImage.alt = settings.profile_image_alt || "Portrait of " + (settings.brand_name || "the site owner");
      const cropX = Number(settings.profile_image_x);
      const cropY = Number(settings.profile_image_y);
      const zoom = Number(settings.profile_image_zoom);
      profileImage.style.objectPosition = `${Number.isFinite(cropX) ? Math.min(100,Math.max(0,cropX)) : 50}% ${Number.isFinite(cropY) ? Math.min(100,Math.max(0,cropY)) : 24}%`;
      profileImage.style.transform = `scale(${Number.isFinite(zoom) ? Math.min(2,Math.max(1,zoom)) : 1})`;
    }
    const primary = document.querySelector(".hero-actions .button");
    if (primary) {
      const href = safeHref(settings.hero_primary_url || "#projects");
      primary.hidden = !settings.hero_primary_label || !href;
      primary.innerHTML = escapeHtml(settings.hero_primary_label || "View projects") + ' <span aria-hidden="true">↗</span>';
      if (href) primary.href = href;
    }
    const secondary = document.querySelector(".hero-actions .text-link");
    if (secondary) {
      const href = safeHref(settings.hero_secondary_url || "#contact");
      secondary.hidden = !settings.hero_secondary_label || !href;
      secondary.textContent = settings.hero_secondary_label || "Contact me";
      if (href) secondary.href = href;
    }
    const resumeLink = document.getElementById("resume-download");
    const resumeURL = safeHref(settings.resume_url);
    if (resumeLink) {
      resumeLink.hidden = String(settings.resume_visible) === "0" || !resumeURL;
      resumeLink.href = resumeURL || "#";
      resumeLink.textContent = settings.resume_label || "Download resume";
      if (resumeURL && /^https?:\/\//i.test(resumeURL)) {
        resumeLink.target = "_blank";
        resumeLink.rel = "noopener noreferrer";
      } else {
        resumeLink.removeAttribute("target");
        resumeLink.removeAttribute("rel");
      }
      if (resumeLink.hidden) resumeLink.removeAttribute("href");
    }
    const nav = document.querySelector(".nav-links");
    if (nav) {
      nav.replaceChildren();
      const hiddenSections = new Set((data.sections || [])
        .filter(section => String(section.visible) === "0")
        .map(section => "#" + section.key));
      (data.navigation || []).forEach(item => {
        const href = safeHref(item.url);
        if (String(item.visible) === "0" || !item.label || !href || hiddenSections.has(href)) return;
        const link = element("a", "", item.label);
        link.href = href;
        if (item.url === "#contact") link.className = "nav-contact";
        if (href === "/admin/login") link.className = "nav-admin";
        nav.appendChild(link);
      });
      if (!Array.from(nav.querySelectorAll("a")).some(link => link.getAttribute("href") === "/admin/login")) {
        const adminLink = element("a", "nav-admin", "Admin");
        adminLink.href = "/admin/login";
        nav.appendChild(adminLink);
      }
    }
    if (settings.theme) applyTheme(JSON.parse(settings.theme));

    const projectList = document.getElementById("project-list");
    if (projectList) projectList.replaceChildren(...renderProjectCards(data.projects));
    const skillList = document.querySelector(".skill-list");
    if (skillList) skillList.replaceChildren(...renderSkills(data.skills));
    const experienceSection = document.querySelector(".experience-section");
    if (experienceSection) {
      experienceSection.querySelectorAll(".timeline-entry").forEach(item => item.remove());
      experienceSection.append(...renderExperience(data.experience));
    }
    const educationTimeline = document.querySelector(".timeline");
    if (educationTimeline) educationTimeline.replaceChildren(...renderEducation(data.education));
    const certList = document.querySelector(".cert-list");
    if (certList) certList.replaceChildren(...renderCertifications(data.certifications));
    applySections(data.sections, data, settings);
  } catch (_) {
    console.error("Could not load public portfolio content.", _);
  }
}

function escapeHtml(value) {
  const div = document.createElement("div");
  div.textContent = value == null ? "" : String(value);
  return div.innerHTML;
}

loadContent();
