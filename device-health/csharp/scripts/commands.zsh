commands() {
  source scripts/commands.zsh
}

list-project-packages() {
  if (( $# < 3 )) { echo "Usage: list-project-packages <[src|test]> <project-suffix (after DeviceHealth.)> <output-file>"; return 1 }
  local dir=$1
  local project=$2
  local dest=$3
  echo "Packages in $project" >> $dest
  dotnet list $dir/DeviceHealth.$project/DeviceHealth.$project.csproj package --include-transitive >> $dest
}

list-packages() {
  if (( $# < 1 )) { echo "Usage: list-packages <output-file>"; return 0 }
  local dest="packages.txt"
  echo "Packages in DeviceHealth Solution" > $dest
  for project (Api Application Domain Infrastructure); do
    list-project-packages src $project $dest
    list-project-packages tests ${project}.Tests $dest
  done 
}

list-project-package-references() {
  if (( $# < 1 )) { echo "Usage: list-project-package-references <csproj-file>..."; return 1 }
  local project
  for project in "$@"; do
    # echo "Package References in $project"
    grep -nH "<PackageReference" "$project"
  done
}

list-package-references() {
  list-project-package-references **/*.csproj(.N)
}
