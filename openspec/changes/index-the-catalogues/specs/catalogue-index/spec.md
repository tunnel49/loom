## Purpose

Says what the command that indexes the catalogues of tunnel49's public repositories reads from GitHub, what is in the index it writes, and when it
writes none.

## ADDED Requirements

### Requirement: One index holds the catalogues of all public repositories
The command SHALL write one file, `index.json`, into the folder that it is given, with exactly the parts `read`, `entities`, `links` and `problems`.
It SHALL ask GitHub at each run which repositories tunnel49 has, and SHALL index each one that GitHub calls public, also an archived one. Of any other
repository, nothing SHALL be in the index or in what the command prints, not even the name.

#### Scenario: A catalogue like loom's
- **WHEN** the only repository has a root file of the kind `Location` that points to `./catalog/*.yaml`, and there a domain, a system in it, and two components and seven resources of that system, one of the components depending on all seven resources
- **THEN** the command succeeds, and the index has 12 entities, the `Location` among them, 17 links and no problem

#### Scenario: An archived repository
- **WHEN** two public repositories have a catalogue, and one of them is archived
- **THEN** the index has the entities of both

#### Scenario: A private repository
- **WHEN** GitHub's list also has a repository `hidden` that is private and one `inside` that is internal, both with a catalogue
- **THEN** the command asks GitHub for nothing of these two, and neither name is in the index or in what it prints

#### Scenario: More repositories than GitHub gives at once
- **WHEN** tunnel49 has 101 public repositories, and GitHub gives 100 at a time
- **THEN** `read` names all 101

### Requirement: A repository is read at one commit
The command SHALL read all files of a repository as they are in one commit, the one that `main` was at when the command asked. `read` SHALL give
for each public repository that commit and the time at which it was read, in UTC, also for one without a catalogue. For a repository without a
`main`, the commit SHALL be `null`.

#### Scenario: main moves on during the run
- **WHEN** a push changes a repository's catalogue files after the command has asked for the commit of `main`
- **THEN** its entities are those of the commit before the push, and `read` gives that commit

#### Scenario: A repository without a main
- **WHEN** the public repository `empty` has no branch `main`
- **THEN** `read` gives `empty` with the commit `null` and the time, and `problems` names it as a repository without a catalogue

### Requirement: The root file says which files belong to a catalogue
The command SHALL read `catalog-info.yaml` in the repository's root and, when that is a `Location`, the files that its `spec.target` and `spec.targets` point
to, each file once. A target is a path from the root, in which `*` stands for any characters but `/`. Only files of the same repository
SHALL be read. The targets of a `Location` in any other file SHALL NOT be followed.

#### Scenario: A pattern
- **WHEN** the root file points to `./catalog/*.yaml` and to `catalog/system-loom.yaml`, and `catalog/` has `system-loom.yaml`, `component-loom.yaml`, `notes.txt` and `old/system-old.yaml`
- **THEN** the index has the entities of the root file, `system-loom.yaml` and `component-loom.yaml`, and no problem

#### Scenario: A target elsewhere
- **WHEN** the root file points to `https://github.com/tunnel49/tackler/blob/main/catalog-info.yaml`, to `../tackler/catalog-info.yaml` and to a file of its own repository
- **THEN** `problems` has an `unreadable-file` about the root file for each of the first two, whose text names the target
- **AND** the entity of the third is in the index

#### Scenario: A Location in another file
- **WHEN** a file that the root file points to is a `Location` with a target of its own
- **THEN** this `Location` is in `entities`, and the file that it points to isn't read

### Requirement: An entity is copied whole under its name
`entities` SHALL have each entity, the root file's included, under its kind and name in lower case, such as `resource:tackler-state-bucket`. A
namespace other than `default` SHALL stand before the name, as in `resource:lab/disk`. An entry SHALL have `from`, which is the repository and the file's path in
it, the `kind` as the file has it, and all of `metadata` and `spec` with their values as the file writes them. A file can hold several entities.

#### Scenario: An entity with a label that is new
- **WHEN** `catalog/resource-tackler-state-bucket.yaml` in `tackler` has the kind `Resource`, the name `tackler-state-bucket`, and a label and an annotation that no other file has
- **THEN** `entities` has `resource:tackler-state-bucket`, with `tackler/catalog/resource-tackler-state-bucket.yaml` as `from`, `Resource` as `kind`, and all that the file has under `metadata` and `spec`

#### Scenario: A value that looks like a date
- **WHEN** a file has the annotation `tunnel49.net/reviewed: 2026-12-30`, without quotes
- **THEN** the index has that annotation with the text `2026-12-30`

#### Scenario: Several entities in one file
- **WHEN** a file holds a system and a component, with a line `---` between them
- **THEN** both are in `entities`, with the same `from`

### Requirement: Links name both ends as the entities are named
`links` SHALL have one entry for each `system`, `domain` and `dependsOn` in the `spec` of an indexed entity, with `from`, `kind` and `to`, and none for
anything else, such as an owner. Both ends SHALL be written like the names in `entities`. Where the file leaves it out, the kind SHALL be that of the
field for `system` and `domain`, and the namespace that of the entity.

#### Scenario: Each kind of link
- **WHEN** the component `loom` has the system `loom`, the owner `group:maintainers` and depends on `Resource:default/key-ring`, and the system `loom` has the domain `platform`
- **THEN** `links` has exactly `component:loom` to `system:loom` as `system`, `component:loom` to `resource:key-ring` as `dependsOn`, and `system:loom` to `domain:platform` as `domain`

#### Scenario: Another namespace
- **WHEN** the resource `disk` in the namespace `lab` has the system `loom`
- **THEN** `links` has an entry from `resource:lab/disk` to `system:lab/loom`

### Requirement: What is wrong is named and stops nothing
`problems` SHALL name each link to an entity that isn't in the index, each file that can't be read, each target that no file fits or that leads elsewhere,
each repository without a `catalog-info.yaml`, and each name that is used twice. Each problem SHALL have its `kind`, the `repository`, the `file` and
a `text` that says what is wrong. The command SHALL index everything else, and succeed.

#### Scenario: A link that leads nowhere
- **WHEN** `resource:tackler-state-bucket` depends on `resource:old-ring`, which no catalogue has
- **THEN** `problems` has a `link-to-nowhere` for `tackler` and the bucket's file, whose text names both, and the link is still in `links`

#### Scenario: A dependsOn without a kind
- **WHEN** a component depends on `key-ring`, and a catalogue has `resource:key-ring`
- **THEN** `links` has the entry with `key-ring` as `to`, and `problems` has a `link-to-nowhere` whose text says that the kind is missing

#### Scenario: A link to another repository
- **WHEN** a component in `loom` depends on a resource that only the catalogue of `tackler` has
- **THEN** the link is in `links`, and no problem names it

#### Scenario: A file that can't be read
- **WHEN** a file of a catalogue isn't YAML, is empty, has no `kind` or no `metadata.name`, has a `system` that is a list or a `dependsOn` that is a number, or has a value that JSON can't hold, such as `.nan`
- **THEN** `problems` has an `unreadable-file` for it that says why, nothing of that file is in `entities`, and the entities of the catalogue's other files are

#### Scenario: A target that no file fits
- **WHEN** the root file points to `./catalog/*.yaml` and to `./gone.yaml`, and there is no `gone.yaml`
- **THEN** `problems` has an `unreadable-file` about the root file whose text names `./gone.yaml`, and the entities from `catalog/` are in the index

#### Scenario: A repository without a catalogue
- **WHEN** `weave` has no `catalog-info.yaml`, and `loom` has a catalogue
- **THEN** `problems` has a `no-catalogue` for `weave` and `weave/catalog-info.yaml`, `read` has the commit of `weave`, and the entities of `loom` are in the index

### Requirement: The first of two entities with one name is kept
When two files have an entity with the same name in `entities`, the index SHALL keep the one from the repository that comes first in the alphabet, and within
one repository the one whose file does. The other's links SHALL be left out with it. The problem SHALL be about the file whose entity is left out, and its
text SHALL name both files.

#### Scenario: Two repositories use one name
- **WHEN** `loom` and `tackler` each have a `resource:key-ring`, with different descriptions and systems, and GitHub's list has `tackler` first
- **THEN** the index has the entity and the link of `loom` alone
- **AND** `problems` has a `name-used-twice` for the file in `tackler`, whose text names both files

#### Scenario: One repository uses a name twice
- **WHEN** `catalog/a.yaml` and `catalog/b.yaml` of one repository both have a `resource:key-ring`
- **THEN** the index has that of `catalog/a.yaml`, and `problems` has a `name-used-twice` for `catalog/b.yaml` whose text names both files

### Requirement: Without all of GitHub's answers there is no index
When GitHub refuses a request, can't be reached or gives only a part of a repository's list of files, the command SHALL fail, say why, and write no index. An
`index.json` that is already in the folder SHALL stay as it was. The command SHALL also fail, before it asks GitHub, when it is called without a folder or
without the settings that it needs.

#### Scenario: GitHub refuses a request
- **WHEN** GitHub answers with status 403 and `API rate limit exceeded` to the request for the repositories, for a commit, for a list of files or for a file, and has answered every request before it
- **THEN** the command fails, what it prints has GitHub's message, and there is no `index.json` in the folder

#### Scenario: An index from an earlier run
- **WHEN** the folder has an `index.json` from an earlier run, and GitHub can't be reached
- **THEN** the command fails and says so, and that file is unchanged

#### Scenario: A list of files that isn't whole
- **WHEN** GitHub says that the list of a repository's files is truncated
- **THEN** the command fails, names the repository, and writes no index

#### Scenario: A wrong call
- **WHEN** the command gets no folder, or `GH_TOKEN` or `GITHUB_API_URL` is missing
- **THEN** it fails and says what is missing, and GitHub isn't asked
