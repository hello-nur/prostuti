/**
 * Typesets the math in a page from resources/views/learn, and turns the pictures of its lessons into ones that can be
 * worked. It gives back a function that takes them down again.
 */
export function enliven(page: ParentNode): () => void {
    let gone = false;
    let takeDown = () => {};
    const math = [...page.querySelectorAll<HTMLElement>('[data-math]')].filter((e) => e.textContent.includes('$'));
    const activities = [...page.querySelectorAll<HTMLElement>('[data-activity]')];
    // Without the code the page still reads as the server drew it.
    if (math.length)
        void import('@/lib/publicMath').then(({ typeset }) => !gone && math.forEach(typeset)).catch(() => undefined);
    if (activities.length)
        void import('@/lib/publicActivities')
            .then(({ mount }) => {
                if (!gone) takeDown = mount(activities);
            })
            .catch(() => undefined);

    return () => {
        gone = true;
        takeDown();
    };
}
