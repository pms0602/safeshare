
const uploadForm = document.getElementById("uploadForm");
const fileInput = document.getElementById("fileInput");
const dropZone = document.getElementById("dropZone");
const uploadButton = document.getElementById("uploadButton");

const selectedFile = document.getElementById("selectedFile");
const progressArea = document.getElementById("progressArea");
const progressBar = document.getElementById("progressBar");
const progressText = document.getElementById("progressText");

const resultArea = document.getElementById("resultArea");
const shareLink = document.getElementById("shareLink");
const copyButton = document.getElementById("copyButton");
const downloadLink = document.getElementById("downloadLink");
const errorMessage = document.getElementById("errorMessage");

let currentFile = null;

const allowedExtensions = [".txt", ".pdf", ".png", ".jpg", ".jpeg"];
const maxFileSize = 10 * 1024 * 1024;

function showError(message) {
    errorMessage.textContent = message;
    errorMessage.classList.remove("hidden");
}

function selectFile(file) {
    errorMessage.classList.add("hidden");
    resultArea.classList.add("hidden");

    if (!file) return;

    const extension = "." + file.name.split(".").pop().toLowerCase();

    if (!allowedExtensions.includes(extension)) {
        currentFile = null;
        uploadButton.disabled = true;
        selectedFile.classList.add("hidden");
        showError("지원하지 않는 파일 형식입니다.");
        return;
    }

    if (file.size > maxFileSize) {
        currentFile = null;
        uploadButton.disabled = true;
        selectedFile.classList.add("hidden");
        showError("파일 크기는 10MB 이하여야 합니다.");
        return;
    }

    currentFile = file;

    selectedFile.textContent =
        `${file.name} (${(file.size / 1024).toFixed(1)} KB)`;

    selectedFile.classList.remove("hidden");
    uploadButton.disabled = false;
}

fileInput.addEventListener("change", () => {
    selectFile(fileInput.files[0]);
});

dropZone.addEventListener("dragover", (event) => {
    event.preventDefault();
    dropZone.classList.add("drag-over");
});

dropZone.addEventListener("dragleave", () => {
    dropZone.classList.remove("drag-over");
});

dropZone.addEventListener("drop", (event) => {
    event.preventDefault();
    dropZone.classList.remove("drag-over");

    const file = event.dataTransfer.files[0];
    selectFile(file);
});

uploadForm.addEventListener("submit", (event) => {
    event.preventDefault();

    if (!currentFile) return;

    const formData = new FormData();
    formData.append("file", currentFile);

    const xhr = new XMLHttpRequest();

    uploadButton.disabled = true;
    progressArea.classList.remove("hidden");
    resultArea.classList.add("hidden");
    errorMessage.classList.add("hidden");

    progressBar.style.width = "0%";
    progressText.textContent = "0%";

    xhr.open("POST", "/api/upload");

    xhr.upload.addEventListener("progress", (event) => {
        if (event.lengthComputable) {
            const percent = Math.round(
                (event.loaded / event.total) * 100
            );

            progressBar.style.width = percent + "%";
            progressText.textContent = percent + "%";
        }
    });

    xhr.onload = () => {
        progressArea.classList.add("hidden");
        uploadButton.disabled = false;

        if (xhr.status === 201) {
            try {
                const result = JSON.parse(xhr.responseText);
                const url = new URL(result.share_url, window.location.origin);

                shareLink.value = url.href;
                downloadLink.href = url.href;

                resultArea.classList.remove("hidden");
            } catch {
                showError("서버 응답을 처리하지 못했습니다.");
            }
        } else {
            showError(xhr.responseText || "파일 업로드에 실패했습니다.");
        }
    };

    xhr.onerror = () => {
        progressArea.classList.add("hidden");
        uploadButton.disabled = false;
        showError("서버와 통신할 수 없습니다.");
    };

    xhr.send(formData);
});

copyButton.addEventListener("click", async () => {
    try {
        await navigator.clipboard.writeText(shareLink.value);
        copyButton.textContent = "복사 완료!";

        setTimeout(() => {
            copyButton.textContent = "복사";
        }, 2000);
    } catch {
        shareLink.select();
        showError("링크 복사에 실패했습니다. 링크를 직접 복사해 주세요.");
    }
});
