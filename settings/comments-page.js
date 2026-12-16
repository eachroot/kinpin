import { showStatus, siteDisplayName } from './site.js';

// For static sites. KinPage publishes a local copy.
export const kinTalkSnippet = '<script src="https://cdn.eachroot.com/kintalk/v1/comments.js" defer></script>';

const commentStates = {
  pending: '待审核',
  approved: '已公开',
  hidden: '已隐藏',
};

const dateFormat = new Intl.DateTimeFormat('zh-CN', { dateStyle: 'medium', timeStyle: 'short' });

export function setupCommentsPage({ api, message, flashCopied, siteHref }) {
  const byId = id => document.getElementById(id);
  const siteFilter = byId('comments-site-filter');
  const searchInput = byId('comments-search');
  const refreshButton = byId('comments-refresh');
  const list = byId('moderation-list');
  const empty = byId('comments-empty');
  const feedback = byId('comments-feedback');
  const siteList = byId('comments-site-list');
  const navBadge = byId('nav-pending-comments');
  const embedBox = byId('comments-page-embed');
  const embedTitle = byId('comments-page-embed-title');
  const embedCode = byId('comments-page-embed-code');
  const embedCopy = byId('comments-page-embed-copy');
  const tabs = [...document.querySelectorAll('[data-comment-tab]')];

  let activeStatus = 'pending';
  let entries = [];
  let busy = false;
  let searchTimer = 0;


  function updateNavBadge(totalPending) {
    if (!navBadge) return;
    const count = Number(totalPending) || 0;
    navBadge.textContent = count > 99 ? '99+' : String(count);
    navBadge.hidden = count <= 0;
  }

  function syncNavBadgeFromSites(listEntries) {
    const total = (listEntries ?? []).reduce((sum, entry) => sum + (entry.commentCounts?.pending ?? 0), 0);
    updateNavBadge(total);
  }

  function updateTabCounts(counts = {}) {
    const totalAll = (counts.pending ?? 0) + (counts.approved ?? 0) + (counts.hidden ?? 0);
    for (const tab of tabs) {
      const key = tab.dataset.commentTab;
      const selected = key === activeStatus;
      tab.setAttribute('aria-pressed', String(selected));
      const countEl = tab.querySelector('[data-tab-count]');
      if (!countEl) continue;
      if (key === 'all') countEl.textContent = String(totalAll);
      else countEl.textContent = String(counts[key] ?? 0);
    }
  }

  function syncSiteOptions(listEntries) {
    entries = listEntries ?? [];
    const previous = siteFilter.value;
    const requested = new URLSearchParams(location.search).get('site') || '';
    const options = [new Option('全部站点', '')];
    for (const entry of entries) {
      const pending = entry.commentCounts?.pending ?? 0;
      const suffix = pending > 0 ? ` (${pending} 待审核)` : '';
      options.push(new Option(siteDisplayName(entry) + suffix, entry.slug));
    }
    siteFilter.replaceChildren(...options);
    const preferred = entries.some(entry => entry.slug === requested) ? requested
      : entries.some(entry => entry.slug === previous) ? previous : '';
    siteFilter.value = preferred;
    renderSiteSwitches();
    renderEmbedBox();
  }

  function renderEmbedBox() {
    embedTitle.textContent = 'KinTalk · 网页评论';
    embedCode.value = kinTalkSnippet;
    embedBox.hidden = false;
  }

  function renderSiteSwitches() {
    if (!entries.length) {
      siteList.replaceChildren();
      return;
    }
    siteList.replaceChildren(...entries.map(entry => {
      const row = document.createElement('li');
      row.className = 'comments-site-item';

      const info = document.createElement('div');
      info.className = 'comments-site-meta';
      const title = document.createElement('button');
      title.type = 'button';
      title.className = 'link-button';
      title.textContent = siteDisplayName(entry);
      title.addEventListener('click', () => {
        siteFilter.value = siteFilter.value === entry.slug ? '' : entry.slug;
        renderEmbedBox();
        renderSiteSwitches();
        load();
      });

      const sub = document.createElement('span');
      sub.className = 'hint';
      const pending = entry.commentCounts?.pending ?? 0;
      sub.textContent = pending > 0 ? pending + ' 条待审核' : '历史留言';

      info.append(title, sub);

      const controls = document.createElement('div');
      controls.className = 'comments-site-controls';
      if (siteFilter.value === entry.slug) {
        row.dataset.selected = 'true';
      }

      const detailLink = document.createElement('a');
      detailLink.href = siteHref(entry.slug);
      detailLink.dataset.consoleLink = '';
      detailLink.className = 'comments-site-detail-link';
      detailLink.textContent = '配置';

      controls.append(detailLink);
      row.append(info, controls);
      return row;
    }));
  }

  function renderRow(item) {
    const li = document.createElement('li');
    li.className = 'moderation-item';

    const top = document.createElement('div');
    top.className = 'moderation-item-head';

    const authorGroup = document.createElement('div');
    authorGroup.className = 'moderation-author';
    const name = document.createElement('strong');
    name.textContent = item.name || '匿名读者';
    const status = document.createElement('span');
    status.className = 'status';
    status.dataset.state = item.status === 'approved' ? 'ready' : item.status === 'pending' ? 'syncing' : 'degraded';
    status.textContent = commentStates[item.status] ?? item.status;
    authorGroup.append(name, status);

    const time = document.createElement('time');
    time.className = 'hint';
    time.dateTime = item.createdAt;
    time.textContent = dateFormat.format(new Date(item.createdAt));

    top.append(authorGroup, time);

    const context = document.createElement('div');
    context.className = 'moderation-context hint';
    const siteLink = document.createElement('a');
    siteLink.href = siteHref(item.siteSlug);
    siteLink.dataset.consoleLink = '';
    siteLink.textContent = item.siteName || item.siteSlug;
    const sep = document.createTextNode(' · 文章 ');
    const article = document.createElement('code');
    article.textContent = item.articleId;
    context.append(siteLink, sep, article);

    const body = document.createElement('p');
    body.className = 'comment-text';
    body.textContent = item.body;

    const actions = document.createElement('div');
    actions.className = 'moderation-actions';
    if (item.status !== 'approved') {
      const approve = document.createElement('button');
      approve.type = 'button';
      approve.className = 'secondary compact';
      approve.textContent = '批准公开';
      approve.addEventListener('click', () => moderate(item, 'approved'));
      actions.append(approve);
    }
    if (item.status !== 'hidden') {
      const hide = document.createElement('button');
      hide.type = 'button';
      hide.className = 'secondary compact';
      hide.textContent = '隐藏';
      hide.addEventListener('click', () => moderate(item, 'hidden'));
      actions.append(hide);
    }

    li.append(top, context, body, actions);
    return li;
  }

  function setBusy(nextBusy) {
    busy = nextBusy;
    refreshButton.disabled = nextBusy;
    siteFilter.disabled = nextBusy;
    for (const tab of tabs) tab.disabled = nextBusy;
    for (const btn of list.querySelectorAll('button')) btn.disabled = nextBusy;
  }

  async function moderate(item, nextStatus) {
    if (busy) return;
    setBusy(true);
    try {
      await api('/api/v1/sites/' + encodeURIComponent(item.siteSlug) + '/comments/' + encodeURIComponent(item.id), {
        method: 'PUT',
        data: { status: nextStatus, expectedStatus: item.status },
      });
      setBusy(false);
      await load();
      message(feedback, nextStatus === 'approved' ? '已批准公开。' : '已隐藏留言。');
    } catch (error) {
      setBusy(false);
      if (error.code === 'comment_status_changed') {
        await load();
      }
      message(feedback, error.message, true);
    }
  }

  async function load() {
    if (busy) return;
    setBusy(true);
    message(feedback, '正在加载评论…');
    try {
      const query = new URLSearchParams({ status: activeStatus });
      if (siteFilter.value) query.set('site', siteFilter.value);
      const q = searchInput.value.trim();
      if (q) query.set('q', q);
      const { payload: page } = await api('/api/v1/sites/comments?' + query.toString());
      updateTabCounts(page.counts);
      if (!siteFilter.value && !q) {
        updateNavBadge(page.counts?.pending ?? 0);
      }
      list.replaceChildren(...page.comments.map(renderRow));
      empty.hidden = page.comments.length > 0;
      message(feedback, '');
      renderSiteSwitches();
      renderEmbedBox();
    } catch (error) {
      message(feedback, error.message, true);
    } finally {
      setBusy(false);
    }
  }

  for (const tab of tabs) {
    tab.addEventListener('click', () => {
      const next = tab.dataset.commentTab;
      if (next === activeStatus || busy) return;
      activeStatus = next;
      load();
    });
  }

  siteFilter.addEventListener('change', () => {
    renderSiteSwitches();
    renderEmbedBox();
    load();
  });

  searchInput.addEventListener('input', () => {
    clearTimeout(searchTimer);
    searchTimer = setTimeout(() => load(), 180);
  });

  refreshButton.addEventListener('click', () => load());

  embedCopy.addEventListener('click', async () => {
    try {
      await navigator.clipboard.writeText(embedCode.value);
      flashCopied(embedCopy);
      message(feedback, '已复制评论嵌入代码。');
    } catch {
      embedCode.focus();
      embedCode.select();
      message(feedback, '已选中嵌入代码，请手动复制。');
    }
  });

  function reset() {
    activeStatus = 'pending';
    entries = [];
    siteFilter.value = '';
    searchInput.value = '';
    embedBox.hidden = true;
    list.replaceChildren();
    siteList.replaceChildren();
    empty.hidden = true;
    updateNavBadge(0);
    updateTabCounts({ pending: 0, approved: 0, hidden: 0 });
    message(feedback, '');
  }

  return {
    syncSites: syncSiteOptions,
    syncNavBadgeFromSites,
    load,
    reset,
    selectSite(slug) {
      siteFilter.value = slug || '';
      renderSiteSwitches();
      renderEmbedBox();
    },
  };
}
