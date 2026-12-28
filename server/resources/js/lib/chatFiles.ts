/** What may be sent in a chat; the server leaves it out where files are off. */
export interface FileRules {
    types: string[];
    mb: number;
    hours: number;
}

const side = 1600;

/** The accept list of the file picker. Any picture the browser can open will do, because it is sent as a JPEG. */
export const acceptFiles = (rules: FileRules) =>
    [
        ...(rules.types.includes('jpg') ? ['image/*'] : []),
        ...rules.types.filter((x) => !['jpg', 'jpeg', 'png'].includes(x)).map((x) => `.${x}`),
    ].join(',');

/** Makes a photo small before it is sent, which saves mobile data and leaves out where it was taken. */
async function shrink(file: File): Promise<File> {
    const picture = await createImageBitmap(file, {
        imageOrientation: 'from-image',
    });
    const scale = Math.min(1, side / Math.max(picture.width, picture.height));
    const canvas = document.createElement('canvas');
    canvas.width = Math.max(1, Math.round(picture.width * scale));
    canvas.height = Math.max(1, Math.round(picture.height * scale));
    const pen = canvas.getContext('2d')!;
    pen.fillStyle = '#fff';
    pen.fillRect(0, 0, canvas.width, canvas.height);
    pen.drawImage(picture, 0, 0, canvas.width, canvas.height);
    picture.close();
    const blob = await new Promise<Blob | null>((done) => canvas.toBlob(done, 'image/jpeg', 0.82));
    if (!blob) throw new Error('the picture could not be saved');
    return new File([blob], `${file.name.replace(/\.[^.]*$/, '') || 'photo'}.jpg`, { type: 'image/jpeg' });
}

/** Gets a chosen file ready to send, or says what is wrong with it. */
export async function readyFile(file: File, rules: FileRules): Promise<File | 'type' | 'size'> {
    let out = file;
    if (file.type.startsWith('image/')) {
        if (!rules.types.includes('jpg')) return 'type';
        try {
            out = await shrink(file);
        } catch {
            return 'type';
        }
    } else if (!rules.types.includes(file.name.split('.').pop()?.toLowerCase() ?? '')) return 'type';
    return out.size > rules.mb * 1024 * 1024 ? 'size' : out;
}

export const sizeText = (bytes: number) =>
    bytes < 1024 * 1024 ? `${Math.max(1, Math.round(bytes / 1024))} KB` : `${(bytes / 1024 / 1024).toFixed(1)} MB`;
