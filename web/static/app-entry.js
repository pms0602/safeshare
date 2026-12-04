
import { upload } from "@vercel/blob/client";

const uploadForm = document.getElementById("uploadForm");
const fileInput = document.getElementById("fileInput");
const dropZone = document.getElementById("dropZone");
const uploadButton = document.getElementById("uploadButton");
const apiKeyInput = document.getElementById("apiKey");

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

uploadForm.addEventListener("submit", async (event) => {
    event.preventDefault();

    if (!currentFile) return;

    const apiKey = apiKeyInput.value.trim();

    if (!apiKey) {
        showError("공용 API Key를 입력해 주세요.");
        return;
    }

    uploadButton.disabled = true;
    progressArea.classList.remove("hidden");
    resultArea.classList.add("hidden");
    errorMessage.classList.add("hidden");

    progressBar.style.width = "0%";
    progressText.textContent = "0%";

    try {
        const blob = await upload(currentFile.name, currentFile, {
            access: "public",
            handleUploadUrl: "/api/upload-go",
            clientPayload: apiKey,
            contentType: currentFile.type,
            multipart: true,

            onUploadProgress: (event) => {
                const percent = Math.round(event.percentage);

                progressBar.style.width = percent + "%";
                progressText.textContent = percent + "%";
            },
        });

        shareLink.value = blob.downloadUrl;
        downloadLink.href = blob.downloadUrl;

        resultArea.classList.remove("hidden");

    } catch (error) {
        showError(error.message || "파일 업로드에 실패했습니다.");

    } finally {
        progressArea.classList.add("hidden");
        uploadButton.disabled = false;
        apiKeyInput.value = "";
    }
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
