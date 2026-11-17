import { Component, viewChild, ElementRef, input, signal, inject, WritableSignal } from '@angular/core'
import { toObservable } from '@angular/core/rxjs-interop'
import { merge, map, switchMap, tap, of, catchError, filter, Observable } from 'rxjs'
import { MessageService } from '@openng/optimus-ui/api'
import { ButtonModule } from '@openng/optimus-ui/button'
import { LeaseHistogram } from '../backend/model/leaseHistogram'
import { LeaseHistogramBucket } from '../backend/model/leaseHistogramBucket'
import { humanCount, getErrorMessage } from '../utils'
import { DHCPService } from '../backend'

@Component({
    selector: 'app-heat-map',
    imports: [ButtonModule],
    templateUrl: './heat-map.component.html',
    styleUrl: './heat-map.component.sass',
})
export class HeatMapComponent {
    private dhcpApi = inject(DHCPService)
    private messageService = inject(MessageService)
    /**
     * The canvas onto which to draw the heat map.
     */
    canvas = viewChild.required<ElementRef<HTMLCanvasElement>>('heatmapCanvas')

    /**
     * The histogram bucket data.
     */
    buckets = input<LeaseHistogramBucket[] | null | undefined>()

    /**
     * The ID of the subnet to show a heat map for.
     */
    subnetID = input<number | null | undefined>()
    private subnetID$ = toObservable(this.subnetID)

    /**
     * The address family to show an overview heat map for.
     */
    addressFamily = input<number | null | undefined>()
    private addressFamily$ = toObservable(this.addressFamily)

    /**
     * The title of the chart. Hard-coded for now, but when this component
     * displays more than one kind of chart, it will matter.
     */
    chartTitle = signal('Allocation Heat Map')

    /**
     * Merge the two inputs into one observable.
     */
    private inputData$ = merge(
        this.subnetID$.pipe(
            // Remove `undefined` or `null` values from the stream.
            filter((value) => !!value),
            map((id) => {
                return { subnetID: id }
            })
        ),
        this.addressFamily$.pipe(
            filter((value) => !!value),
            map((family) => {
                return { addressFamily: family }
            })
        )
    )

    /**
     * Whenever new input arrives, change the chart to "loading" and then fire a
     * web request.
     */
    private apiRequest$ = this.inputData$.pipe(
        tap((_) => {
            this.render(null)
        }),
        switchMap((inputs) => {
            return this.toAPIRequest(inputs)
        })
    )

    /**
     * Convert the input data into an API request to the Stork backend.
     *
     * If the input data is not valid, provide error text for the component instead.
     */
    private toAPIRequest(value: { subnetID: number } | { addressFamily: number }): Observable<any> {
        if ('subnetID' in value && value.subnetID) {
            return this.dhcpApi.getSubnetAllocationHistogram(value.subnetID)
        } else if ('addressFamily' in value && value.addressFamily) {
            if (value.addressFamily == 4 || value.addressFamily == 6) {
                return this.dhcpApi.getAllSubnetsAllocationHistogram(value.addressFamily)
            } else {
                console.log(
                    'Usage error: heat-map.component cannot display an allocation overview histogram for address family',
                    value.addressFamily
                )
                return of(`you want DHCPv${value.addressFamily}?`)
            }
        } else {
            return of("misuse of toAPIRequest\ncan't generate request for\n" + JSON.stringify(value))
        }
    }

    /**
     * A gradient from a dark purple, through a middle red, to a very pale yellow,
     * which approximately mimics the blackbody radiation curve. (Because, you
     * know, *heat* map.)
     */
    private gradientStops = ['oklch(0.3504 0.1503 330.39)', 'oklch(0.581 0.2303 30)', 'oklch(0.9599 0.0504 89.76)']

    /**
     * Add the list of colors as stops to the provided gradient, equally spaced.
     */
    private addStopsToGradient(gradient: CanvasGradient, stops: string[]) {
        const divisor = stops.length - 1
        if (divisor < 1) {
            return
        }
        for (const [idx, stopColor] of stops.entries()) {
            gradient.addColorStop(idx / divisor, stopColor)
        }
    }

    /**
     * Compute color mix percentage values for a point along a gradient.
     *
     * Given a list of gradient stops (equally spaced with the first and last
     * stops at 0 and 1 respectively) and a point between them (range [0,1]),
     * compute the percentage values for each color such that the CSS
     * `color-mix()` function will produce the same color as one would obtain by
     * sampling the gradient at that point. The percentages will be returned as a
     * list, in order corresponding to the input stops list.
     *
     * The linear interpolations done in this function only produce correct color
     * results when the output percentages are mixed in a perceptually linear
     * color space, such as okLab.
     */
    private sampleGradientAt(stops: string[], point: number): string[] {
        const divisor = stops.length - 1
        let result = Array(stops.length).fill(0)
        for (let idx = 1; idx < stops.length; idx++) {
            const prevStop = (idx - 1) / divisor
            const thisStop = idx / divisor
            if (prevStop <= point && point <= thisStop) {
                //   lerp(v_0, v_1, t) = l = v_0 * (1 - t) + v_1 * t  // definition
                //                       l = v_0 - v_0 * t + v_1 * t  // multiply v_0
                //                 l - v_0 = -v_0 * t + v_1 * t       // subtract v_0
                //                 l - v_0 = t * (-v_0 + v_1)         // factor out t
                //                 l - v_0 = t * (v_1 - v_0)          // commutative property
                // (l - v_0) / (v_1 - v_0) = t                        // divide (v_1 - v_0)
                const lerpPercent = ((point - prevStop) / (thisStop - prevStop)) * 100
                result[idx - 1] = 100 - lerpPercent
                result[idx] = lerpPercent
            }
        }
        return result.map((value) => `${value}%`)
    }

    /**
     * Get the foreground text color for the canvas based on light/dark mode.
     */
    private getCanvasTextColor(ctx: CanvasRenderingContext2D): string {
        if (getComputedStyle(ctx.canvas).colorScheme === 'dark') {
            return 'white'
        } else {
            return 'black'
        }
    }

    /**
     * Render the buckets as a chart.
     */
    private render(histogram: LeaseHistogram | string | null | undefined) {
        const ctx = this.canvas().nativeElement.getContext('2d')
        ctx.reset()
        if (!histogram) {
            this.renderLegend(ctx, null, null)
            this.renderStatus(ctx, 'Data Loading…')
            return
        }
        if (typeof histogram === 'string') {
            this.renderLegend(ctx, null, null)
            this.renderStatus(ctx, histogram)
            return
        }
        // Uncomment these for troubleshooting layout issues. They draw a box around
        // the edge of the canvas.
        // ctx.lineWidth = 2
        // ctx.strokeRect(0, 0, ctx.canvas.width, ctx.canvas.height)
        this.renderLegend(ctx, histogram.legendMin, histogram.legendMax)
        this.renderGrid(ctx, histogram)
    }

    /**
     * Render the chart legend.
     */
    private renderLegend(
        ctx: CanvasRenderingContext2D,
        minValue: number | null | undefined,
        maxValue: number | null | undefined
    ) {
        // Layout constants (for easy fiddling).
      const width = ctx.canvas.width
			const height = ctx.canvas.height
        const horizontalAxisMargin = 40
        const verticalAxisMargin = 28
        const horizontalMarginMultiplier = 2
        // Compute the label used for the maximum value end of the legend.
      const gradientHorizontalMargin = horizontalAxisMargin * horizontalMarginMultiplier
			// '0' is a sensible assumption for the minimum value.
        const minValueLabel = minValue ? humanCount(minValue) : '0'
        const maxValueLabel = maxValue ? humanCount(maxValue) : '?'
        ctx.font = "24px 'Open Sans', 'Helvetica Neue', sans-serif"
        ctx.fillStyle = this.getCanvasTextColor(ctx)
        const minMetrics = ctx.measureText(minValueLabel)
        const maxMetrics = ctx.measureText(maxValueLabel)
        // Draw the legend labels, centered on the margin points.
        ctx.fillText(minValueLabel, horizontalAxisMargin - minMetrics.width / 2, verticalAxisMargin)
        ctx.fillText(maxValueLabel, width - horizontalAxisMargin - maxMetrics.width / 2, verticalAxisMargin)
        // Create the gradient used for the legend.
        // TODO: this is mixed in sRGB, but it should be mixed in okLab. Fix this
        // when the WhatWG comes up with a way to specify which color space should
        // be used specifically for canvas gradient operations.
        const legendGradient = ctx.createLinearGradient(
            gradientHorizontalMargin,
            verticalAxisMargin,
            width - gradientHorizontalMargin,
            verticalAxisMargin
        )
        this.addStopsToGradient(legendGradient, this.gradientStops)
        ctx.fillStyle = legendGradient
        // The height of the legend bar is the same height as the bounding box for
        // the text labels on either side of it.
        const barHeight = maxMetrics.fontBoundingBoxAscent + maxMetrics.fontBoundingBoxDescent
        ctx.fillRect(
            gradientHorizontalMargin,
            // The upper-left corner of the gradient box should begin at the same y
            // coordinate as the top edge of the text bounding box. Text is drawn
            // aligned to its baseline, so we must subtract the distance between the
            // baseline and the top of the text bounding box.
            verticalAxisMargin - maxMetrics.fontBoundingBoxAscent,
            width - gradientHorizontalMargin * 2,
            barHeight
        )
    }

    /**
     * Render a message indicating that the chart data is loading.
     */
    private renderStatus(ctx: CanvasRenderingContext2D, loadingMsg: string) {
        const width = ctx.canvas.width
        const height = ctx.canvas.height
        ctx.fillStyle = this.getCanvasTextColor(ctx)
        const metrics = ctx.measureText(loadingMsg)
        ctx.fillText(loadingMsg, width / 2 - metrics.width / 2, height / 2)
    }

    /**
     * Zip two arrays (of the same length) together.
     */
    private zip(a: any[], b: any[]): [any, any][] {
        return a.map((value, idx) => [value, b[idx]])
    }

    /**
     * Render the grid of buckets.
     */
    private renderGrid(ctx: CanvasRenderingContext2D, histogram: LeaseHistogram) {
        // Layout constants for easy fiddling.
        const verticalLeadingMargin = 50
        const squareSize = 32
        const squareGap = 2
        const bucketsPerRow = 16
        // Computed values based on the above constants.
        const gridSize = squareSize * bucketsPerRow + squareGap * (bucketsPerRow - 1)
      const horizontalMargin = (ctx.canvas.width - gridSize) / 2
			const legendMax = histogram.legendMax < 1 ? 1 : histogram.legendMax
        for (const bucket of histogram.buckets) {
            const bucketIdx = bucket.bucket - 1
            const bucketRow = Math.floor(bucketIdx / bucketsPerRow)
            const bucketCol = bucketIdx % bucketsPerRow
            const bucketOriginX = horizontalMargin + bucketCol * squareSize + bucketCol * squareGap
            const bucketOriginY = verticalLeadingMargin + bucketRow * squareSize + bucketRow * squareGap
            const colorMixPercentages = this.sampleGradientAt(
                this.gradientStops,
                bucket.frequency / legendMax
            )
            const colorStr = this.zip(this.gradientStops, colorMixPercentages)
                .map(([stop, percent]) => `${stop} ${percent}`)
                .join(', ')
            ctx.fillStyle = `color-mix(in oklch, ${colorStr})`
            ctx.fillRect(bucketOriginX, bucketOriginY, squareSize, squareSize)
        }
    }

/**
	* Copy the Canvas contents to the clipboard as a PNG image.
 */
	copyChartToClipboard() {
		this.canvas().nativeElement.toBlob((blob) => {
			const item = new ClipboardItem({ "image/png": blob })
			navigator.clipboard.write([item])
		})
	}
	
    ngOnInit(): void {
        const component = this
        let subscription = this.apiRequest$.subscribe({
            next: (data) => {
                component.render(data)
            },
            error: (err) => {
                const msg = getErrorMessage(err)
                this.messageService.add({
                    severity: 'error',
                    summary: 'Cannot get histogram',
                    detail: 'Error getting histogram data: ' + msg,
                    life: 10_000,
                })
            },
        })
    }
}
