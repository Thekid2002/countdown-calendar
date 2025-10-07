let events = [];
let editingId = null;
let granularity = 'ymdhms';
let searchQuery = '';

document.getElementById('granularity').addEventListener('change', e => granularity = e.target.value);
document.getElementById('search').addEventListener('input', e => {
    searchQuery = e.target.value.toLowerCase();
    render();
});

function formatDate(isoString){
    const d = new Date(isoString);
    return d.toLocaleString(undefined, {
        year: 'numeric', month: 'short', day: 'numeric',
        hour: '2-digit', minute: '2-digit', second: '2-digit'
    });
}

function formatCountdown(targetISO){
    const now = new Date(), target = new Date(targetISO);
    if (target <= now) return "Event passed";

    let y = target.getFullYear() - now.getFullYear();
    let mo = target.getMonth() - now.getMonth();
    let d = target.getDate() - now.getDate();
    let h = target.getHours() - now.getHours();
    let m = target.getMinutes() - now.getMinutes();
    let s = target.getSeconds() - now.getSeconds();

    if (s < 0) { s += 60; m--; }
    if (m < 0) { m += 60; h--; }
    if (h < 0) { h += 24; d--; }
    if (d < 0) {
        const prevMonthDays = new Date(target.getFullYear(), target.getMonth(), 0).getDate();
        d += prevMonthDays; mo--;
    }
    if (mo < 0) { mo += 12; y--; }

    const parts = [];
    switch (granularity) {
        case 'ymdhms':
            if (y > 0) parts.push(`${y}y`);
            if (mo > 0) parts.push(`${mo}mo`);
            if (d > 0) parts.push(`${d}d`);
            parts.push(`${String(h).padStart(2,'0')}h`, `${String(m).padStart(2,'0')}m`, `${String(s).padStart(2,'0')}s`);
            break;
        case 'mdhms':
            if (mo + y*12 > 0) parts.push(`${mo + y*12}mo`);
            if (d > 0) parts.push(`${d}d`);
            parts.push(`${String(h).padStart(2,'0')}h`, `${String(m).padStart(2,'0')}m`, `${String(s).padStart(2,'0')}s`);
            break;
        case 'dhms':
            const totalDays = d + mo*30 + y*365;
            parts.push(`${totalDays}d`, `${String(h).padStart(2,'0')}h`, `${String(m).padStart(2,'0')}m`, `${String(s).padStart(2,'0')}s`);
            break;
    }
    return parts.join(' ');
}

async function render(){
    const list = document.getElementById('list');
    list.innerHTML = '';
    events = await fetchEvents();

    let filtered = [...events];
    if (searchQuery) {
        filtered = filtered.filter(ev => ev.name.toLowerCase().includes(searchQuery));
    }

    filtered.sort((a,b)=>{
        if(a.favorite && !b.favorite) return -1;
        if(!a.favorite && b.favorite) return 1;
        return new Date(a.time) - new Date(b.time);
    });

    filtered.forEach(ev => {
        const hasPassed = new Date(ev.time) <= new Date();
        const li = document.createElement('li');
        li.setAttribute('data-id', ev.id);

        if (editingId === ev.id) {
            const dtLocal = new Date(ev.time);

            dtLocal.setHours(dtLocal.getHours() + 1);

            const localValue = dtLocal.toISOString().slice(0, 16);
            li.innerHTML = `
                    <div>
                        <input type="text" id="edit-name" value="${ev.name}">
                        <input type="datetime-local" id="edit-time" value="${localValue}">
                        <button class="save" onclick="saveEdit(${ev.id})">Save</button>
                        <button class="cancel" onclick="cancelEdit()">Cancel</button>
                    </div>`;
        } else {
            li.innerHTML = `
                    <div class="info">
                        <span class="name ${hasPassed ? 'passed' : ''}">${ev.name}</span>
                        <span class="datetime">${formatDate(ev.time)}</span>
                    </div>
                    <span class="countdown">${formatCountdown(ev.time)}</span>
                    <button class="edit" onclick="startEdit(${ev.id})">Edit</button>
                    <button class="delete" onclick="deleteEvent(${ev.id})">×</button>
                    <button class="star ${ev.favorite ? 'favorited' : ''}" onclick="togglefavorite(${ev.id}, ${!ev.favorite})">★</button>
                `;
        }

        list.appendChild(li);
    });
}

function updateTimes(){
    events.forEach(ev => {
        const li = document.querySelector(`li[data-id="${ev.id}"]`);
        if (!li) return;

        const dtEl = li.querySelector('.datetime');
        if (dtEl) dtEl.textContent = formatDate(ev.time);

        const cdEl = li.querySelector('.countdown');
        if (cdEl && editingId !== ev.id) {
            cdEl.textContent = formatCountdown(ev.time);
        }
    });
}

async function fetchEvents(){
    const res = await fetch('/events');
    return await res.json();
}

async function deleteEvent(id){
    await fetch(`/deleteevent?id=${encodeURIComponent(id)}`, { method: 'DELETE' });
    fetchEvents();
}

function startEdit(id){
    editingId = id;
    render();
}

function cancelEdit(){
    editingId = null;
    render();
}

async function saveEdit(id){
    const newName = document.getElementById('edit-name').value.trim();
    const newTimeInput = document.getElementById('edit-time').value;
    if (!newName || !newTimeInput) return;

    const isoTime = new Date(newTimeInput).toISOString();
    await fetch('/editevent', {
        method: 'PUT',
        headers: {'Content-Type': 'application/json'},
        body: JSON.stringify({id, name: newName, time: isoTime})
    });
    editingId = null;
    render();
}

async function togglefavorite(id, favorite){
    await fetch('/favoriteevent', {
        method: 'PUT',
        headers: {'Content-Type': 'application/json'},
        body: JSON.stringify({id, 'favorite': favorite})
    });
    render();
}

document.getElementById('eventForm').addEventListener('submit', async e => {
    e.preventDefault();
    const name = document.getElementById('name').value.trim();
    const timeInput = document.getElementById('time').value;
    if (!name || !timeInput) return;

    const isoTime = new Date(timeInput).toISOString();
    await fetch('/addevent', {
        method: 'POST',
        headers: {'Content-Type': 'application/json'},
        body: JSON.stringify({name, time: isoTime})
    });
    e.target.reset();
    render();
});

setInterval(updateTimes, 1000);
render();