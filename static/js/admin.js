// Режим администрирования
let isAdminMode = false;

function toggleAdminMode() {
    const toggle = document.getElementById('adminModeToggle');
    if (!toggle) return;
    isAdminMode = toggle.checked;
    
    if (isAdminMode) {
        document.body.classList.add('admin-mode');
        showCategoryActions(true);
        addEditButtons();
        showMessage('Режим редактирования включен. Нажмите на кнопку ✏️ для редактирования.', '#28a745');
    } else {
        document.body.classList.remove('admin-mode');
        showCategoryActions(false);
        removeEditButtons();
        showMessage('Режим редактирования выключен.', '#17a2b8');
    }
}

// Показать/скрыть кнопки действий с категориями
function showCategoryActions(show) {
    const actions = document.querySelectorAll('.category-actions');
    actions.forEach(action => {
        action.style.display = show ? 'flex' : 'none';
    });
}

// Добавление кнопок редактирования
function addEditButtons() {
    const elements = document.querySelectorAll('[data-editable]');
    elements.forEach(el => {
        if (!el.querySelector('.edit-icon-btn')) {
            const btn = document.createElement('button');
            btn.innerHTML = '✏️';
            btn.className = 'edit-icon-btn';
            btn.style.cssText = `
                position: absolute;
                top: -10px;
                right: -10px;
                background: #E8A735;
                color: white;
                border: none;
                border-radius: 50%;
                width: 28px;
                height: 28px;
                font-size: 12px;
                cursor: pointer;
                box-shadow: 0 2px 8px rgba(0,0,0,0.2);
                z-index: 100;
                transition: all 0.3s;
            `;
            btn.onclick = (e) => {
                e.stopPropagation();
                const content = el.innerText;
                openEditor(el.dataset.editable, content);
            };
            el.style.position = 'relative';
            el.appendChild(btn);
        }
    });
}

// Удаление кнопок редактирования
function removeEditButtons() {
    document.querySelectorAll('.edit-icon-btn').forEach(btn => btn.remove());
}

function openEditor(section, currentContent) {
    const modal = document.getElementById('editModal');
    const textarea = document.getElementById('editContent');
    const sectionInput = document.getElementById('editSection');
    
    if (!modal || !textarea || !sectionInput) return;
    
    textarea.value = currentContent || '';
    sectionInput.value = section;
    modal.classList.add('active');
}

function saveContent() {
    const section = document.getElementById('editSection').value;
    const content = document.getElementById('editContent').value;
    
    fetch('/api/update-content', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ section: section, content: content })
    })
    .then(res => res.json())
    .then(data => {
        if (data.success) {
            const elements = document.querySelectorAll(`[data-editable="${section}"]`);
            elements.forEach(el => {
                el.innerText = content;
            });
            closeModal();
            showMessage('Текст обновлен!', '#28a745');
        }
    })
    .catch(err => console.error('Ошибка:', err));
}

function closeModal() {
    const modal = document.getElementById('editModal');
    if (modal) modal.classList.remove('active');
}

// Функции для управления категориями
let currentCategoryId = null;

function openCategoryModal(categoryId = null, categoryName = '') {
    const modal = document.getElementById('categoryModal');
    const title = document.getElementById('categoryModalTitle');
    const idInput = document.getElementById('categoryId');
    const nameInput = document.getElementById('categoryName');
    
    if (!modal) return;
    
    currentCategoryId = categoryId;
    
    if (categoryId) {
        title.innerText = '✏️ Редактировать категорию';
        nameInput.value = categoryName;
    } else {
        title.innerText = '➕ Добавить категорию';
        nameInput.value = '';
    }
    
    modal.classList.add('active');
}

function closeCategoryModal() {
    const modal = document.getElementById('categoryModal');
    if (modal) modal.classList.remove('active');
    currentCategoryId = null;
}

function saveCategory() {
    const name = document.getElementById('categoryName').value.trim();
    
    if (!name) {
        showMessage('Введите название категории!', '#dc3545');
        return;
    }
    
    const url = currentCategoryId ? `/admin/edit-category/${currentCategoryId}` : '/admin/create-category';
    const formData = new FormData();
    formData.append('name', name);
    if (currentCategoryId) {
        formData.append('id', currentCategoryId);
    }
    
    fetch(url, {
        method: 'POST',
        body: formData
    })
    .then(response => {
        if (response.ok) {
            closeCategoryModal();
            showMessage(currentCategoryId ? 'Категория обновлена!' : 'Категория добавлена!', '#28a745');
            setTimeout(() => location.reload(), 1000);
        } else {
            showMessage('Ошибка при сохранении!', '#dc3545');
        }
    })
    .catch(err => {
        console.error('Ошибка:', err);
        showMessage('Ошибка при сохранении категории!', '#dc3545');
    });
}

function deleteCategory(categoryId, categoryName) {
    if (confirm(`Удалить категорию "${categoryName}"? Все товары в этой категории останутся без категории.`)) {
        fetch(`/admin/delete-category/${categoryId}`, {
            method: 'POST'
        })
        .then(() => {
            showMessage('Категория удалена!', '#28a745');
            setTimeout(() => location.reload(), 1000);
        })
        .catch(err => {
            console.error('Ошибка:', err);
            showMessage('Ошибка при удалении категории!', '#dc3545');
        });
    }
}

function filterProducts(category) {
    const cards = document.querySelectorAll('.product-card');
    cards.forEach(card => {
        if (card.classList.contains('add-product-card')) return;
        if (category === 'all' || card.dataset.category === category) {
            card.style.display = 'block';
        } else {
            card.style.display = 'none';
        }
    });
}

function showMessage(msg, color) {
    const div = document.createElement('div');
    div.textContent = msg;
    div.style.cssText = `position:fixed;bottom:80px;left:50%;transform:translateX(-50%);background:${color};color:white;padding:10px 20px;border-radius:30px;z-index:1002;font-size:14px;`;
    document.body.appendChild(div);
    setTimeout(() => div.remove(), 2000);
}

document.addEventListener('DOMContentLoaded', function() {
    // Инициализация кнопок категорий
    document.querySelectorAll('.edit-category-btn').forEach(btn => {
        btn.addEventListener('click', (e) => {
            e.stopPropagation();
            const id = btn.dataset.id;
            const name = btn.dataset.name;
            openCategoryModal(id, name);
        });
    });
    
    document.querySelectorAll('.delete-category-btn').forEach(btn => {
        btn.addEventListener('click', (e) => {
            e.stopPropagation();
            const id = btn.dataset.id;
            const name = btn.dataset.name;
            deleteCategory(id, name);
        });
    });
    
    // Если админ и переключатель включен, показываем кнопки
    const toggle = document.getElementById('adminModeToggle');
    if (toggle && toggle.checked) {
        showCategoryActions(true);
        addEditButtons();
    }
    
    // Фильтрация категорий
    document.querySelectorAll('.category-btn').forEach(btn => {
        btn.addEventListener('click', () => {
            const category = btn.dataset.category;
            document.querySelectorAll('.category-btn').forEach(b => b.classList.remove('active'));
            btn.classList.add('active');
            filterProducts(category);
        });
    });
});

// Глобальные функции для вызова из HTML
window.openCategoryModal = openCategoryModal;
window.toggleAdminMode = toggleAdminMode;
window.closeModal = closeModal;
window.saveContent = saveContent;
window.closeCategoryModal = closeCategoryModal;
window.saveCategory = saveCategory;
