import { Component, output, signal, ViewChild, inject } from '@angular/core'
import { DHCPService, MigrationStatus } from '../backend'
import { Table, TableLazyLoadEvent, TableModule } from '@openng/optimus-ui/table'
import { ConfirmationService, MessageService } from '@openng/optimus-ui/api'
import { getErrorMessage } from '../utils'
import { lastValueFrom } from 'rxjs'
import { ConfirmDialog } from '@openng/optimus-ui/confirmdialog'
import { Button } from '@openng/optimus-ui/button'
import { ManagedAccessDirective } from '../managed-access.directive'
import { RouterLink } from '@angular/router'

import { Tag } from '@openng/optimus-ui/tag'
import { Tooltip } from '@openng/optimus-ui/tooltip'
import { ProgressBar } from '@openng/optimus-ui/progressbar'
import { LocaltimePipe } from '../pipes/localtime.pipe'
import { PluralizePipe } from '../pipes/pluralize.pipe'
import { DurationPipe } from '../pipes/duration.pipe'

/**
 * This component implements a table of configuration migrations.
 * The list of migrations is paged.
 */
@Component({
    selector: 'app-config-migration-table',
    templateUrl: './config-migration-table.component.html',
    styleUrl: './config-migration-table.component.sass',
    imports: [
        ConfirmDialog,
        Button,
        ManagedAccessDirective,
        TableModule,
        RouterLink,
        Tag,
        Tooltip,
        ProgressBar,
        LocaltimePipe,
        PluralizePipe,
        DurationPipe,
    ],
})
export class ConfigMigrationTableComponent {
    private dhcpApi = inject(DHCPService)
    private messageService = inject(MessageService)
    private confirmationService = inject(ConfirmationService)

    /**
     * Event emitted when the user wants to clear finished migrations.
     */
    clearMigrations = output<void>()

    /**
     * Event emitted when the user wants to cancel a migration.
     * Emits the ID of the migration to cancel.
     */
    cancelMigration = output<number>()

    /**
     * OptimusUI table instance.
     */
    @ViewChild('configMigrationTable') table: Table

    /**
     * Flag keeping track of whether table data is loading.
     *
     * A signal(), not a plain field: mutated from loadData()'s
     * .then()/.catch()/.finally() callbacks below, i.e. async-mutated
     * local state rather than something driven by a template event.
     */
    dataLoading = signal(false)

    /**
     * Data collection of migrations in the table.
     */
    dataCollection = signal<MigrationStatus[]>([])

    /**
     * Total number of records in the table.
     */
    totalRecords = signal(0)

    /**
     * Loads configuration migrations from the database into the component.
     *
     * @param event Event object containing an index if the first row, maximum
     * number of rows to be returned. If it is not specified, the current
     * values are used when available.
     */
    loadData(event: TableLazyLoadEvent) {
        // Indicate that migrations refresh is in progress.
        this.dataLoading.set(true)

        lastValueFrom(this.dhcpApi.getMigrations(event?.first ?? this.table.first, event?.rows ?? this.table.rows))
            .then((data) => {
                this.dataCollection.set(data.items ?? [])
                this.totalRecords.set(data.total ?? 0)
            })
            .catch((err) => {
                const msg = getErrorMessage(err)
                this.messageService.add({
                    severity: 'error',
                    summary: 'Cannot get configuration migrations list',
                    detail: 'Error getting configuration migrations list: ' + msg,
                    life: 10000,
                })
            })
            .finally(() => {
                this.dataLoading.set(false)
            })
    }

    /**
     * Emits an event to clear finished migrations
     */
    clearFinishedMigrations() {
        this.confirmationService.confirm({
            message: 'Are you sure you want to clear finished migrations?',
            header: 'Clear finished migrations',
            icon: 'pi pi-exclamation-triangle',
            rejectButtonProps: {
                icon: 'pi pi-times',
            },
            acceptButtonProps: {
                icon: 'pi pi-check',
            },
            accept: () => {
                this.clearMigrations.emit()
            },
        })
    }

    /**
     * Emits an event to cancel a specific migration
     *
     * @param migrationId ID of the migration to cancel
     */
    cancel(migrationId: number) {
        this.cancelMigration.emit(migrationId)
    }

    /**
     * Gets the completion percentage of the specific migration.
     */
    getCompletionPercentage(status: MigrationStatus): number {
        if (status.totalItemsCount === 0) {
            return 0
        }
        return Math.round((status.processedItemsCount / status.totalItemsCount) * 100)
    }
}
