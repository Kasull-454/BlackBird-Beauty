# BlackBird Beauty: a Go app (MyGo), GTK 3 loaded at run time through purego,
# so the libraries it needs are listed by hand below.
%global debug_package %{nil}
%global goipath github.com/egoist/mygo

Name:           sic-blackbird-beauty
Version:        0.1.0
Release:        2%{?dist}
Summary:        Combine parts of icon themes into a new one, light and dark

License:        MIT
URL:            https://github.com/Kasull-454/BlackBird-Beauty
Source0:        %{url}/archive/v%{version}/BlackBird-Beauty-%{version}.tar.gz
# the Go modules, made by packaging/make-vendor.sh: the build is offline
Source1:        %{url}/releases/download/v%{version}/%{name}-%{version}-vendor.tar.xz

ExclusiveArch:  x86_64 aarch64

# MyGo asks for Go 1.27.3; any 1.27 compiles it (see %%prep). Fedora 45 and later
BuildRequires:  golang >= 1.27
BuildRequires:  desktop-file-utils

# opened with dlopen, which the automatic dependencies do not see
# (both arches are 64-bit)
Requires:       libgtk-3.so.0()(64bit)
Requires:       libcairo.so.2()(64bit)
Requires:       libharfbuzz.so.0()(64bit)
Requires:       libfontconfig.so.1()(64bit)
Requires:       libepoxy.so.0()(64bit)
Requires:       libEGL.so.1()(64bit)
# the menu in Plasma's Global Menu, on Wayland (libchiyuki's appmenu)
Requires:       libwayland-client.so.0()(64bit)
Requires:       hicolor-icon-theme
# "Scarica set", reading the colour scheme, making the pack the system's theme
Recommends:     knewstuff
Recommends:     kf6-kconfig
Recommends:     plasma-workspace

%description
BlackBird Beauty takes parts of the icon themes installed on the system and
combines them into a new theme, BlackBird, in a light and a dark variant: for
each context (apps, folders, file types, actions...) the sets to take icons
from, in order, and single icons chosen by hand. The packs are copies, with a
CREDITS.md listing the source themes and their licenses.

Personal-use app, Italian only, written mostly by an AI model.

%prep
%autosetup -n BlackBird-Beauty-%{version}
tar -xJf %{SOURCE1} -C app
# Go 1.27.3 → 1.27: patch releases do not change the language
sed -i 's/^go 1\.27\.[0-9]*$/go 1.27/' app/go.mod
sed -i 's/^\(## explicit; go 1\.27\)\.[0-9]*$/\1/' app/vendor/modules.txt

%build
cd app
export GOFLAGS="-mod=vendor -buildvcs=false"
export GOTOOLCHAIN=local
go build -trimpath -buildmode=pie \
    -tags mygo_noinspector \
    -ldflags "-s -w -B 0x$(head -c20 /dev/urandom | od -An -tx1 | tr -d ' \n') \
      -X '%{goipath}.production=1' \
      -X '%{goipath}.packageName=BlackBird Beauty' \
      -X '%{goipath}.packageVersion=%{version}' \
      -X '%{goipath}.packageIdentifier=dev.moissanite.sicblackbirdbeauty'" \
    -o %{name} .

%install
install -Dpm 0755 app/%{name} %{buildroot}%{_bindir}/%{name}
install -Dpm 0644 app/assets/icons/icon.svg \
    %{buildroot}%{_datadir}/icons/hicolor/scalable/apps/%{name}.svg
sed -e 's|@APPDIR@/%{name}\.png|%{name}|' -e 's|@APPDIR@/||' \
    app/packaging/%{name}.desktop > %{name}.desktop
desktop-file-install --dir=%{buildroot}%{_datadir}/applications %{name}.desktop

%check
desktop-file-validate %{buildroot}%{_datadir}/applications/%{name}.desktop
cd app
export GOFLAGS="-mod=vendor -buildvcs=false"
export GOTOOLCHAIN=local
# the tests that need the installed themes skip themselves
go test ./internal/...

%files
%license LICENSE
%doc README.md
%{_bindir}/%{name}
%{_datadir}/applications/%{name}.desktop
%{_datadir}/icons/hicolor/scalable/apps/%{name}.svg

%changelog
* Thu Dec 24 2026 Kasull-454 - 0.1.0-2
- Require libwayland-client, opened with dlopen for the Global Menu

* Wed Dec 09 2026 Kasull-454 - 0.1.0-1
- First package
