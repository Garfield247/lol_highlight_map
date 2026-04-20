<template>
  <div class="image-upload">
    <div v-if="imageUrl" class="image-preview">
      <img :src="imageUrl" :alt="label" />
      <button type="button" class="image-remove" @click="removeImage">×</button>
    </div>
    <div v-else class="image-upload-placeholder">
      <input
        ref="fileInput"
        type="file"
        :accept="accept"
        style="display: none"
        @change="handleFileSelect"
      />
      <button type="button" class="image-upload-button" @click="$refs.fileInput.click()">
        选择{{ label }}
      </button>
    </div>
    <div v-if="imageType === 'avatar' && showCrop && cropImage" class="image-crop-container">
      <div class="crop-preview">
        <img ref="cropImageRef" :src="cropImage" alt="Crop preview" @load="initCrop" />
        <div
          v-if="cropBox"
          class="crop-box"
          :style="{
            left: cropBox.x + 'px',
            top: cropBox.y + 'px',
            width: cropBox.width + 'px',
            height: cropBox.height + 'px'
          }"
          @mousedown="startDrag"
        ></div>
      </div>
      <div class="crop-controls">
        <button type="button" class="map-control-button" @click="confirmCrop">确认裁切</button>
        <button type="button" class="map-control-button map-control-button--secondary" @click="cancelCrop">
          取消
        </button>
      </div>
    </div>
    <div v-if="uploading" class="upload-status">上传中...</div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch } from "vue";
import axios from "axios";

interface Props {
  modelValue?: string;
  imageType: "avatar" | "logo";
  label?: string;
}

const props = withDefaults(defineProps<Props>(), {
  label: "图片"
});

const emit = defineEmits<{
  "update:modelValue": [value: string];
}>();

const fileInput = ref<HTMLInputElement | null>(null);
const cropImageRef = ref<HTMLImageElement | null>(null);
const imageUrl = ref<string>(props.modelValue || "");
const cropImage = ref<string>("");
const showCrop = ref(false);
const uploading = ref(false);
const cropBox = ref<{ x: number; y: number; width: number; height: number } | null>(null);
const isDragging = ref(false);
const dragStart = ref<{ x: number; y: number } | null>(null);

const accept = computed(() => {
  if (props.imageType === "avatar") {
    return "image/jpeg,image/png";
  }
  return "image/png";
});

watch(
  () => props.modelValue,
  (val) => {
    imageUrl.value = val || "";
  }
);

watch(imageUrl, (val) => {
  emit("update:modelValue", val);
});

function handleFileSelect(e: Event) {
  const target = e.target as HTMLInputElement;
  const file = target.files?.[0];
  if (!file) return;

  // 验证文件类型
  if (props.imageType === "avatar") {
    if (!file.type.match(/^image\/(jpeg|png)$/)) {
      alert("头像仅支持 JPEG 和 PNG 格式");
      return;
    }
  } else {
    if (file.type !== "image/png") {
      alert("Logo 仅支持 PNG 格式");
      return;
    }
  }

  if (props.imageType === "avatar") {
    // 头像需要裁切
    const reader = new FileReader();
    reader.onload = (e) => {
      cropImage.value = e.target?.result as string;
      showCrop.value = true;
    };
    reader.readAsDataURL(file);
  } else {
    // Logo 直接上传
    uploadImage(file);
  }
}

function initCrop() {
  if (!cropImageRef.value) return;
  const img = cropImageRef.value;
  const containerWidth = img.offsetWidth;
  const containerHeight = img.offsetHeight;

  // 初始化裁切框（居中，正方形，占图片的 80%）
  const size = Math.min(containerWidth, containerHeight) * 0.8;
  cropBox.value = {
    x: (containerWidth - size) / 2,
    y: (containerHeight - size) / 2,
    width: size,
    height: size
  };
}

function startDrag(e: MouseEvent) {
  if (!cropBox.value) return;
  isDragging.value = true;
  dragStart.value = {
    x: e.clientX - cropBox.value.x,
    y: e.clientY - cropBox.value.y
  };
  document.addEventListener("mousemove", onDrag);
  document.addEventListener("mouseup", endDrag);
}

function onDrag(e: MouseEvent) {
  if (!isDragging.value || !dragStart.value || !cropImageRef.value || !cropBox.value) return;
  const img = cropImageRef.value;
  const rect = img.getBoundingClientRect();
  const x = e.clientX - rect.left - dragStart.value.x;
  const y = e.clientY - rect.top - dragStart.value.y;

  // 限制在图片范围内
  cropBox.value.x = Math.max(0, Math.min(x, img.offsetWidth - cropBox.value.width));
  cropBox.value.y = Math.max(0, Math.min(y, img.offsetHeight - cropBox.value.height));
}

function endDrag() {
  isDragging.value = false;
  dragStart.value = null;
  document.removeEventListener("mousemove", onDrag);
  document.removeEventListener("mouseup", endDrag);
}

async function confirmCrop() {
  if (!fileInput.value?.files?.[0] || !cropImageRef.value || !cropBox.value) return;

  const file = fileInput.value.files[0];
  const img = cropImageRef.value;
  const rect = cropBox.value;

  // 计算归一化坐标
  const cropX = rect.x / img.offsetWidth;
  const cropY = rect.y / img.offsetHeight;
  const cropWidth = rect.width / img.offsetWidth;
  const cropHeight = rect.height / img.offsetHeight;

  showCrop.value = false;
  await uploadImage(file, cropX, cropY, cropWidth, cropHeight);
}

function cancelCrop() {
  showCrop.value = false;
  cropImage.value = "";
  if (fileInput.value) {
    fileInput.value.value = "";
  }
}

async function uploadImage(
  file: File,
  cropX?: number,
  cropY?: number,
  cropWidth?: number,
  cropHeight?: number
) {
  uploading.value = true;
  try {
    const formData = new FormData();
    formData.append("file", file);
    formData.append("image_type", props.imageType);
    if (cropX !== undefined && cropY !== undefined && cropWidth !== undefined && cropHeight !== undefined) {
      formData.append("crop_x", cropX.toString());
      formData.append("crop_y", cropY.toString());
      formData.append("crop_width", cropWidth.toString());
      formData.append("crop_height", cropHeight.toString());
    }

    const res = await axios.post("/api/admin/upload/image", formData, {
      headers: {
        "Content-Type": "multipart/form-data"
      }
    });

    if (res.data?.code === 0 && res.data?.data?.url) {
      imageUrl.value = res.data.data.url;
    } else {
      alert("上传失败: " + (res.data?.msg || "未知错误"));
    }
  } catch (error: any) {
    alert("上传失败: " + (error.response?.data?.msg || error.message));
  } finally {
    uploading.value = false;
    if (fileInput.value) {
      fileInput.value.value = "";
    }
  }
}

function removeImage() {
  imageUrl.value = "";
  emit("update:modelValue", "");
}
</script>

<style scoped>
.image-upload {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.image-preview {
  position: relative;
  display: inline-block;
  width: 80px;
  height: 80px;
}

.image-preview img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  border-radius: 4px;
  border: 1px solid rgba(200, 155, 60, 0.3);
}

.image-remove {
  position: absolute;
  top: -8px;
  right: -8px;
  width: 24px;
  height: 24px;
  border-radius: 50%;
  background: var(--lol-danger);
  color: white;
  border: none;
  cursor: pointer;
  font-size: 18px;
  line-height: 1;
  display: flex;
  align-items: center;
  justify-content: center;
}

.image-upload-placeholder {
  display: flex;
  align-items: center;
}

.image-upload-button {
  padding: 6px 12px;
  border-radius: 4px;
  border: 1px solid rgba(200, 155, 60, 0.6);
  background: radial-gradient(circle at top, #1b2838 0, #050c18 70%);
  color: var(--lol-text-main);
  font-size: 12px;
  cursor: pointer;
}

.image-upload-button:hover {
  border-color: var(--lol-gold);
  box-shadow: 0 0 6px rgba(200, 155, 60, 0.5);
}

.image-crop-container {
  margin-top: 12px;
  padding: 12px;
  border: 1px solid rgba(30, 40, 45, 0.9);
  border-radius: 8px;
  background: radial-gradient(circle at top, #0f1928 0, #050912 70%);
}

.crop-preview {
  position: relative;
  max-width: 400px;
  max-height: 400px;
  margin-bottom: 12px;
}

.crop-preview img {
  max-width: 100%;
  max-height: 100%;
  display: block;
}

.crop-box {
  position: absolute;
  border: 2px solid var(--lol-gold);
  cursor: move;
  box-shadow: 0 0 0 9999px rgba(0, 0, 0, 0.5);
}

.crop-controls {
  display: flex;
  gap: 8px;
}

.upload-status {
  font-size: 12px;
  color: var(--lol-text-sub);
}
</style>

