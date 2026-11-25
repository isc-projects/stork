package dumper

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	dbmodel "isc.org/stork/server/database/model"
	dbmodeltest "isc.org/stork/server/database/model/test"
	dbtest "isc.org/stork/server/database/test"
	"isc.org/stork/server/dumper/dump"
	storkutil "isc.org/stork/util"
)

// Test that the saver is properly constructed.
func TestConstructSaver(t *testing.T) {
	// Act
	saver := newTarballSaver(
		json.Marshal,
		func(dump dump.Dump, artifact dump.Artifact) string { return "" },
	)

	// Assert
	require.NotNil(t, saver)
}

// Test that the saver creates the archive from the empty data.
func TestSaverSaveEmptyDumpList(t *testing.T) {
	// Arrange
	saver := newTarballSaver(
		json.Marshal,
		func(dump dump.Dump, artifact dump.Artifact) string { return "" },
	)
	var buffer bytes.Buffer

	// Act
	err := saver.Save(&buffer, []dump.Dump{})

	// Assert
	require.NoError(t, err)
	// Validate that the buffer plausibly contains GZip data.
	bufBytes := buffer.Bytes()
	require.Greater(t, len(bufBytes), 3)
	require.Equal(t, uint8(0x1F), bufBytes[0]) // Magic number byte 1
	require.Equal(t, uint8(0x8B), bufBytes[1]) // Magic number byte 2
	require.Equal(t, uint8(0x08), bufBytes[2]) // Compression method (8, Deflate)
}

// Test that the saver creates the archive from the non-empty data.
func TestSaverSaveFilledDumpList(t *testing.T) {
	// Arrange
	saver := newTarballSaver(
		json.Marshal,
		func(dump dump.Dump, artifact dump.Artifact) string {
			return dump.GetName() + artifact.GetName()
		},
	)
	var buffer bytes.Buffer

	// Act
	dumps := []dump.Dump{
		dump.NewBasicDump(
			"foo",
			dump.NewBasicStructArtifact("bar", 42),
		),
		dump.NewBasicDump(
			"baz",
			dump.NewBasicBinaryArtifact("biz", ".ext", []byte{42, 24}),
			dump.NewBasicStructArtifact("boz", "buz"),
		),
	}
	err := saver.Save(&buffer, dumps)

	// Assert
	require.NoError(t, err)
	require.GreaterOrEqual(t, buffer.Len(), 100)
}

// Test that the output tarball has proper content.
func TestSavedTarball(t *testing.T) {
	// Arrange
	saver := newTarballSaver(
		json.Marshal,
		func(dump dump.Dump, artifact dump.Artifact) string {
			return dump.GetName() + artifact.GetName()
		},
	)
	var buffer bytes.Buffer

	dumps := []dump.Dump{
		dump.NewBasicDump(
			"foo",
			dump.NewBasicStructArtifact("bar", 42),
		),
		dump.NewBasicDump(
			"baz",
			dump.NewBasicBinaryArtifact("biz", ".ext", []byte{42, 24}),
			dump.NewBasicStructArtifact("boz", "buz"),
		),
	}
	_ = saver.Save(&buffer, dumps)
	bufferBytes := buffer.Bytes()

	expectedFooBarContent, _ := json.Marshal(42)
	expectedBazBozContent, _ := json.Marshal("buz")

	// Act
	filenames, listErr := storkutil.ListFilesInTarball(bytes.NewReader(bufferBytes))
	fooBarContent, fooBarErr := storkutil.SearchFileInTarball(bytes.NewReader(bufferBytes), "foobar")
	bazBozContent, bazBozErr := storkutil.SearchFileInTarball(bytes.NewReader(bufferBytes), "bazboz")

	// Assert
	require.NoError(t, listErr)
	require.NoError(t, fooBarErr)
	require.NoError(t, bazBozErr)

	require.Len(t, filenames, 3)

	require.EqualValues(t, expectedFooBarContent, fooBarContent)
	require.EqualValues(t, expectedBazBozContent, bazBozContent)
}

// Test if the tarball is properly saved to file.
func TestSavedTarballToFile(t *testing.T) {
	// Arrange
	saver := newTarballSaver(
		json.Marshal,
		func(dump dump.Dump, artifact dump.Artifact) string {
			return dump.GetName() + artifact.GetName()
		},
	)
	file, _ := os.CreateTemp("", "*")
	defer (func() {
		file.Close()
		os.Remove(file.Name())
	})()

	bufferWriter := bufio.NewWriter(file)

	// Act
	err := saver.Save(bufferWriter, []dump.Dump{})
	_ = bufferWriter.Flush()
	stat, _ := file.Stat()
	position, _ := file.Seek(0, io.SeekCurrent)

	// Assert
	require.NoError(t, err)
	require.NotZero(t, stat.Size())
	require.NotZero(t, position)
}

// Test that the dumps are properly executed and saved to tarball.
func TestSavedDumpToTarball(t *testing.T) {
	// Arrange
	db, _, teardown := dbtest.SetupDatabaseTestCase(t)
	defer teardown()

	_ = dbmodel.InitializeSettings(db, 42)
	machine, _ := dbmodeltest.NewMachine(db)
	_, _ = machine.NewKeaDHCPv4Server()
	_ = dbmodel.AddEvent(db, &dbmodel.Event{
		Text: "foo", Level: dbmodel.EvError, Details: "bar",
		Relations: &dbmodel.Relations{MachineID: machine.ID},
	})

	dbMachine, _ := dbmodel.GetMachineByID(db, machine.ID)

	machineDump := dump.NewMachineDump(dbMachine)
	eventsDump := dump.NewEventsDump(db, dbMachine)
	settingsDump := dump.NewSettingsDump(db)

	dumps := []dump.Dump{machineDump, eventsDump, settingsDump}

	var i int
	saver := newTarballSaver(
		json.Marshal,
		func(dump dump.Dump, artifact dump.Artifact) string {
			i++
			return fmt.Sprint(i)
		},
	)
	var buffer bytes.Buffer

	// Act
	var err []error
	for _, d := range dumps {
		err = append(err, d.Execute())
	}
	errSave := saver.Save(&buffer, dumps)

	// Assert
	for _, e := range err {
		require.NoError(t, e)
	}
	require.NoError(t, errSave)
}
