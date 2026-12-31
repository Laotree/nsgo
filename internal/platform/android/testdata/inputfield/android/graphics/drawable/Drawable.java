package android.graphics.drawable;

import android.graphics.Canvas;
import android.graphics.ColorFilter;
import android.graphics.Rect;

public class Drawable {
    public int tint;
    private Rect bounds = new Rect();

    public void draw(Canvas canvas) { canvas.themeDraws++; }
    public void setBounds(Rect bounds) { this.bounds = bounds; }
    public Rect getBounds() { return bounds; }
    public int getIntrinsicWidth() { return -1; }
    public int getIntrinsicHeight() { return -1; }
    public boolean getPadding(Rect padding) { return false; }
    public void setAlpha(int alpha) {}
    public void setColorFilter(ColorFilter filter) {}
    public int getOpacity() { return 0; }
    public void invalidateSelf() {}
    /** Only the theme's drawables, tinted 0, are made again. */
    public class ConstantState {
        public Drawable newDrawable(android.content.res.Resources resources) { return new Drawable(); }
    }

    public ConstantState getConstantState() { return new ConstantState(); }
    public Drawable mutate() { return this; }
    public void setTint(int tint) { this.tint = tint; }
}
