
import { timingSafeEqual } from "node:crypto";
import { handleUpload } from "@vercel/blob/client";

const MAX_FILE_SIZE = 10 * 1024 * 1024;

const allowedExtensions = [
    ".txt",
    ".pdf",
    ".png",
    ".jpg",
    ".jpeg",
];

const allowedContentTypes = [
    "text/plain",
    "application/pdf",
    "image/png",
    "image/jpeg",
];

function isValidApiKey(inputKey, savedKey) {
    if (!inputKey || !savedKey) return false;

    const input = Buffer.from(inputKey);
    const saved = Buffer.from(savedKey);

    if (input.length !== saved.length) return false;

    return timingSafeEqual(input, saved);
}

export default {
    async fetch(request) {
        if (request.method !== "POST") {
            return Response.json(
                { error: "Method Not Allowed" },
                { status: 405 }
            );
        }

        if (!process.env.SAFESHARE_UPLOAD_KEY) {
            return Response.json(
                { error: "Upload authentication is not configured." },
                { status: 500 }
            );
        }

        try {
            const body = await request.json();

            const result = await handleUpload({
                body,
                request,

                onBeforeGenerateToken: async (
                    pathname,
                    clientPayload
                ) => {
                    if (
                        !isValidApiKey(
                            clientPayload,
                            process.env.SAFESHARE_UPLOAD_KEY
                        )
                    ) {
                        throw new Error("Invalid API Key");
                    }

                    const extension =
                        "." + pathname.split(".").pop().toLowerCase();

                    if (!allowedExtensions.includes(extension)) {
                        throw new Error("Unsupported file extension");
                    }

                    return {
                        allowedContentTypes,
                        maximumSizeInBytes: MAX_FILE_SIZE,
                        addRandomSuffix: true,
                    };
                },

                onUploadCompleted: async () => {
                    // Upload completion callback
                },
            });

            return Response.json(result);

        } catch (error) {
            const message =
                error instanceof Error
                    ? error.message
                    : "Upload failed";

            const status =
                message === "Invalid API Key" ? 401 : 400;

            return Response.json(
                { error: message },
                { status }
            );
        }
    },
};
