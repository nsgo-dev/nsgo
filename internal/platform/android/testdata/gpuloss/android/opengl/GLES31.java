package android.opengl;

public final class GLES31 {
    public static final int GL_DRAW_INDIRECT_BUFFER = 0x8F3F;
    public static final int GL_COMPUTE_SHADER = 0x91B9;
    public static final int GL_SHADER_STORAGE_BUFFER = 0x90D2;
    public static final int GL_DISPATCH_INDIRECT_BUFFER = 0x90EE;
    public static final int GL_READ_ONLY = 0x88B8;
    public static final int GL_WRITE_ONLY = 0x88B9;
    public static final int GL_READ_WRITE = 0x88BA;
    public static final int GL_VERTEX_ATTRIB_ARRAY_BARRIER_BIT = 0x00000001;
    public static final int GL_ELEMENT_ARRAY_BARRIER_BIT = 0x00000002;
    public static final int GL_UNIFORM_BARRIER_BIT = 0x00000004;
    public static final int GL_TEXTURE_FETCH_BARRIER_BIT = 0x00000008;
    public static final int GL_SHADER_IMAGE_ACCESS_BARRIER_BIT = 0x00000020;
    public static final int GL_COMMAND_BARRIER_BIT = 0x00000040;
    public static final int GL_PIXEL_BUFFER_BARRIER_BIT = 0x00000080;
    public static final int GL_TEXTURE_UPDATE_BARRIER_BIT = 0x00000100;
    public static final int GL_BUFFER_UPDATE_BARRIER_BIT = 0x00000200;
    public static final int GL_FRAMEBUFFER_BARRIER_BIT = 0x00000400;
    public static final int GL_SHADER_STORAGE_BARRIER_BIT = 0x00002000;
    public static final int GL_MAX_COMPUTE_SHADER_STORAGE_BLOCKS = 0x90DB;
    public static final int GL_MAX_SHADER_STORAGE_BLOCK_SIZE = 0x90DE;
    public static final int GL_SHADER_STORAGE_BUFFER_OFFSET_ALIGNMENT = 0x90DF;
    public static final int GL_MAX_COMPUTE_WORK_GROUP_INVOCATIONS = 0x90EB;
    public static final int GL_MAX_COMPUTE_IMAGE_UNIFORMS = 0x91BD;
    public static final int GL_MAX_COMPUTE_WORK_GROUP_COUNT = 0x91BE;
    public static final int GL_MAX_COMPUTE_WORK_GROUP_SIZE = 0x91BF;
    public static final int GL_MAX_IMAGE_UNITS = 0x8F38;

    /** Whether the driver goes on writing the level of a texture that was bound first, as ANGLE did before google/angle@57524dc99ea5. */
    public static boolean keepsFirstLevel;
    public static int dispatchCount;
    private static final java.util.Map<Integer, Integer> firstLevels = new java.util.HashMap<>();
    private static long image;

    public static void glBindImageTexture(int unit, int texture, int level, boolean layered, int layer, int access, int format) {
        int first = firstLevels.computeIfAbsent(texture, t -> level);
        image = GLES30.levelKey(texture, keepsFirstLevel ? first : level);
    }
    /** Writes the color bindsImageLevels's shader makes of its uniform to the bound level. */
    public static void glDispatchCompute(int num_groups_x, int num_groups_y, int num_groups_z) {
        dispatchCount++;
        GLES30.levels.put(image, new byte[] {(byte) (255 * GLES30.uniform), (byte) (255 * (1 - GLES30.uniform)), 0, (byte) 255});
    }
    public static void glDispatchComputeIndirect(long indirect) {}
    public static void glDrawArraysIndirect(int mode, long offset) {}
    public static void glDrawElementsIndirect(int mode, int type, long offset) {}
    public static void glMemoryBarrier(int barriers) {}
}
