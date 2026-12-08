import os
import sys

import matplotlib

# --- режим вывода ---
# SHOW=1     — открывать окна по очереди (по умолчанию); окно закрыл -> следующее
# SAVE_PNG=1 — дополнительно сохранять PNG в текущую папку
SHOW = os.environ.get("SHOW_PLOTS", "1") != "0"
SAVE_PNG = os.environ.get("SAVE_PNG", "0") == "1"

# если GUI-бэкенда нет (сервер, «немой» Agg) — показывать нечего, пишем файлы
if matplotlib.get_backend().lower() in {"agg", "pdf", "ps", "svg", "cairo", "template"}:
    SHOW, SAVE_PNG = False, True

import matplotlib.pyplot as plt
import numpy as np
import pandas as pd
from scipy.cluster.hierarchy import dendrogram, linkage
from sklearn.cluster import DBSCAN, AgglomerativeClustering, KMeans
from sklearn.metrics import (
    adjusted_rand_score,
    calinski_harabasz_score,
    davies_bouldin_score,
    normalized_mutual_info_score,
    silhouette_score,
)
from sklearn.neighbors import NearestNeighbors
from sklearn.preprocessing import StandardScaler

# ↑/↓ в названиях колонок не кодируются в cp1251-консоли — не роняем печать
sys.stdout.reconfigure(errors="replace")

np.random.seed(11)
plt.rcParams["figure.dpi"] = 110
plt.rcParams["font.family"] = "DejaVu Sans"


# ============================================================
# ХЕЛПЕРЫ ВЫВОДА
# ============================================================
def finish(fig, name, title=None):
    """Показать фигуру в окне (закрыл окно — идём к следующей) и/или сохранить PNG."""
    try:
        fig.canvas.manager.set_window_title(title or name)
    except Exception:
        pass
    if SAVE_PNG:
        fig.savefig(name, bbox_inches="tight", dpi=130, facecolor="white")
        print(f"[OK] сохранено: {name}")
    if SHOW:
        plt.show()  # блокирует, пока окно не закроют
    plt.close(fig)


def save(fig, name, title=None):
    finish(fig, name, title)


def df_to_png(df, filename, title="", col_width_scale=1.6, font_size=11):
    """Рисует DataFrame как таблицу и показывает её в окне."""
    n_rows, n_cols = df.shape
    mean_chars = max(len(str(c)) for c in df.columns)
    for col in df.columns:
        mean_chars = max(mean_chars, int(df[col].astype(str).str.len().mean()))
    cell_w = 0.12 * mean_chars * col_width_scale
    cell_h = 0.42
    fig_w = max(6.0, cell_w * n_cols + 0.8)
    fig_h = max(1.6, cell_h * (n_rows + 1) + (1.0 if title else 0.5))

    fig, ax = plt.subplots(figsize=(fig_w, fig_h))
    ax.axis("off")

    tbl = ax.table(
        cellText=df.astype(str).values,
        colLabels=list(df.columns),
        cellLoc="center",
        loc="center",
    )
    tbl.auto_set_font_size(False)
    tbl.set_fontsize(font_size)
    tbl.scale(1, 1.6)

    for (r, c), cell in tbl.get_celld().items():
        if r == 0:
            cell.set_facecolor("#dbe5f1")
            cell.set_text_props(weight="bold")

    if title:
        ax.set_title(title, fontsize=13, pad=12, weight="bold")

    fig.tight_layout()
    finish(fig, filename, title or filename)


# ============================================================
# 1. ГЕНЕРАЦИЯ НЕТРИВИАЛЬНОГО ДАТАСЕТА
# ============================================================
# A — компактный сферический (верхний левый угол)
A = np.random.randn(150, 2) * 0.45 + np.array([-5.0, 4.2])

# B — вытянутая «сигара» с наклоном (нижний правый угол)
M = np.array([[1.3, -0.8], [0.1, 0.55]])
B = np.random.randn(120, 2) @ M.T + np.array([5.8, -3.2])

# C — кольцо (невыпуклый кластер), смещено от центра
angles = np.random.uniform(0, 2 * np.pi, 190)
radii = 2.5 + np.random.randn(190) * 0.2
C = np.column_stack([radii * np.cos(angles), radii * np.sin(angles)]) + np.array(
    [-1.2, 0.5]
)

# D — незамкнутая дуга (тоже невыпуклая, но не копия кольца)
t = np.random.uniform(np.deg2rad(40), np.deg2rad(150), 80)
D = (
    np.column_stack([2.2 * np.cos(t), 2.2 * np.sin(t)])
    + np.array([-5.0, -6.0])
)

# шум
noise = np.random.uniform(-8, 8, (60, 2))

X = np.vstack([A, B, C, D, noise])
y_true = np.concatenate(
    [
        np.zeros(len(A), int),
        np.ones(len(B), int),
        np.full(len(C), 2),
        np.full(len(D), 3),
        np.full(len(noise), -1),
    ]
)

perm = np.random.permutation(len(X))
X, y_true = X[perm], y_true[perm]
print("Размер датасета:", X.shape)


# ============================================================
# 2. СТАНДАРТИЗАЦИЯ
# ============================================================
scaler = StandardScaler()
X_scaled = scaler.fit_transform(X)


# ============================================================
# 3–5. КЛАСТЕРИЗАЦИЯ ТРЕМЯ АЛГОРИТМАМИ
# ============================================================
labels_km = KMeans(n_clusters=4, n_init=20, random_state=42).fit_predict(X_scaled)
labels_agg = AgglomerativeClustering(n_clusters=4, linkage="ward").fit_predict(X_scaled)
db = DBSCAN(eps=0.25, min_samples=5)
labels_db = db.fit_predict(X_scaled)


# ============================================================
# 6. МЕТРИКИ + ТАБЛИЦЫ В PNG
# ============================================================
results = []
for name, labels in [
    ("K-Means (k=4)", labels_km),
    ("Ward (k=4)", labels_agg),
    ("DBSCAN (eps=0.25)", labels_db),
]:
    mask = labels != -1
    results.append(
        {
            "Алгоритм": name,
            "Кластеров": len(set(labels[mask])),
            "Шум": int((labels == -1).sum()),
            "Silhouette ↑": round(silhouette_score(X_scaled[mask], labels[mask]), 3),
            "Davies-Bouldin ↓": round(
                davies_bouldin_score(X_scaled[mask], labels[mask]), 3
            ),
            "Calinski-Harabasz ↑": round(
                calinski_harabasz_score(X_scaled[mask], labels[mask]), 1
            ),
            "ARI ↑": round(adjusted_rand_score(y_true, labels), 3),
            "NMI ↑": round(normalized_mutual_info_score(y_true, labels), 3),
        }
    )

df_metrics = pd.DataFrame(results)
print("\n=== Сводная таблица метрик ===")
print(df_metrics.to_string(index=False))
df_to_png(df_metrics, "tbl1_metrics.png", title="Сводная таблица метрик кластеризации")


# --- crosstab: кластеры × истинные метки ---
def make_crosstab(labels):
    ct = pd.crosstab(labels, y_true).rename_axis("cluster").reset_index()
    ct["cluster"] = ct["cluster"].replace({-1: "шум"})
    ct.columns = ["cluster"] + [
        ("шум" if c == -1 else f"true {c}") for c in ct.columns[1:]
    ]
    return ct


ct_km = make_crosstab(labels_km)
ct_agg = make_crosstab(labels_agg)
ct_db = make_crosstab(labels_db)

print("\n=== crosstab K-Means ===")
print(ct_km.to_string(index=False))
print("\n=== crosstab Ward ===")
print(ct_agg.to_string(index=False))
print("\n=== crosstab DBSCAN ===")
print(ct_db.to_string(index=False))

df_to_png(ct_km, "tbl2_crosstab_km.png", title="K-Means: кластеры vs истинные метки")
df_to_png(ct_agg, "tbl3_crosstab_ward.png", title="Ward: кластеры vs истинные метки")
df_to_png(ct_db, "tbl4_crosstab_dbscan.png", title="DBSCAN: кластеры vs истинные метки")


# ============================================================
# 7. ИСХОДНЫЕ ДАННЫЕ
# ============================================================
colors_true = {-1: "k", 0: "tab:blue", 1: "tab:orange", 2: "tab:green", 3: "tab:red"}

fig, ax = plt.subplots(figsize=(7, 6))
for lab, c in colors_true.items():
    m = y_true == lab
    marker = "x" if lab == -1 else "o"
    ax.scatter(
        X[m, 0],
        X[m, 1],
        c=c,
        marker=marker,
        s=28,
        label=("шум" if lab == -1 else f"кластер {lab}"),
        edgecolors="k" if lab != -1 else None,
        linewidths=0.3,
    )
ax.set_xlabel("x1")
ax.set_ylabel("x2")
ax.set_title("Исходный датасет (истинные метки)")
ax.legend()
ax.grid(alpha=0.3)
save(fig, "fig1_data.png", "1. Исходный датасет (истинные метки)")


# ============================================================
# 8. ДЕНДРОГРАММА
# ============================================================
Z = linkage(X_scaled, method="ward")
fig, ax = plt.subplots(figsize=(11, 4.5))
dendrogram(Z, truncate_mode="lastp", p=30, color_threshold=15, ax=ax)
ax.axhline(y=18, color="r", linestyle="--", label="порог ≈ 4 кластера")
ax.set_title("Дендрограмма (Ward)")
ax.set_ylabel("Расстояние объединения")
ax.legend()
save(fig, "fig2_dendrogram.png", "2. Дендрограмма Ward")


# ============================================================
# 9. ПОДБОР ПАРАМЕТРОВ
# ============================================================
# --- локоть и силуэт для K-Means + таблица чисел ---
inertias, sils, ks = [], [], []
for k in range(2, 11):
    km = KMeans(n_clusters=k, n_init=10, random_state=42).fit(X_scaled)
    ks.append(k)
    inertias.append(round(km.inertia_, 2))
    sils.append(round(silhouette_score(X_scaled, km.labels_), 3))

df_elbow = pd.DataFrame({"k": ks, "WCSS ↓": inertias, "Silhouette ↑": sils})
print("\n=== K-Means: WCSS и Silhouette по k ===")
print(df_elbow.to_string(index=False))
df_to_png(
    df_elbow, "tbl5_elbow_values.png", title="K-Means: значения WCSS и Silhouette по k"
)

fig, axes = plt.subplots(1, 2, figsize=(12, 4.5))
axes[0].plot(ks, inertias, "o-")
axes[0].set_xlabel("k")
axes[0].set_ylabel("Инерция (WCSS)")
axes[0].set_title("Метод локтя для K-Means")
axes[0].grid(alpha=0.3)
axes[1].plot(ks, sils, "o-", color="tab:green")
axes[1].set_xlabel("k")
axes[1].set_ylabel("Silhouette")
axes[1].set_title("Силуэт в зависимости от k")
axes[1].grid(alpha=0.3)
save(fig, "fig3_elbow.png", "3. Метод локтя и силуэт для K-Means")

# --- k-график для DBSCAN ---
nn = NearestNeighbors(n_neighbors=5).fit(X_scaled)
dist, _ = nn.kneighbors(X_scaled)
fig, ax = plt.subplots(figsize=(8, 4.5))
ax.plot(np.sort(dist[:, -1]))
ax.axhline(y=0.25, color="r", linestyle="--", label="выбранный eps = 0.25")
ax.set_xlabel("Точки, отсортированные по 5-му соседу")
ax.set_ylabel("Расстояние до 5-го соседа")
ax.set_title("k-график для подбора eps в DBSCAN")
ax.legend()
ax.grid(alpha=0.3)
save(fig, "fig4_kdist.png", "4. k-график для подбора eps (DBSCAN)")

# --- сетка параметров DBSCAN + таблица ---
rows = []
for eps in [0.15, 0.18, 0.20, 0.22, 0.25, 0.30]:
    for ms in [3, 4, 5, 7]:
        lab = DBSCAN(eps=eps, min_samples=ms).fit_predict(X_scaled)
        n_cl = len(set(lab)) - (1 if -1 in lab else 0)
        rows.append(
            {
                "eps": eps,
                "min_samples": ms,
                "Кластеров": n_cl,
                "Шум": int((lab == -1).sum()),
            }
        )

df_dbscan_grid = pd.DataFrame(rows)
print("\n=== DBSCAN: сетка eps × min_samples ===")
print(df_dbscan_grid.to_string(index=False))
df_to_png(
    df_dbscan_grid,
    "tbl6_dbscan_grid.png",
    title="DBSCAN: чувствительность к eps и min_samples",
)


# ============================================================
# 10. РЕЗУЛЬТАТЫ КЛАСТЕРИЗАЦИИ (3 панели)
# ============================================================
fig, axes = plt.subplots(1, 3, figsize=(16, 4.8), sharex=True, sharey=True)
titles = ["K-Means (k=4)", "Ward (k=4)", "DBSCAN (eps=0.25)"]

for ax, labels, title in zip(axes, [labels_km, labels_agg, labels_db], titles):
    for lab in sorted(set(labels)):
        m = labels == lab
        if lab == -1:
            ax.scatter(
                X_scaled[m, 0], X_scaled[m, 1], c="k", marker="x", s=40, label="шум"
            )
        else:
            ax.scatter(
                X_scaled[m, 0],
                X_scaled[m, 1],
                s=28,
                label=f"кластер {lab}",
                edgecolors="k",
                linewidths=0.3,
            )
    ax.set_title(title)
    ax.legend(fontsize=8)
    ax.grid(alpha=0.3)

axes[0].set_xlabel("x1 (scaled)")
axes[0].set_ylabel("x2 (scaled)")
save(fig, "fig5_clusters.png", "5. Результаты: K-Means / Ward / DBSCAN")

print("\nГотово. " + ("Окна показаны по очереди." if SHOW else "Все графики и таблицы сохранены в текущую директорию."))
